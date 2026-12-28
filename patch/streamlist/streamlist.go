// Package streamlist lists every release a title offers as Stremio streams,
// after the automatic one. It is an addition to Ether made by the
// ether-stremio build and is not part of the official project.
package streamlist

import (
	"context"
	"fmt"
	"log/slog"
	"os"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/braedonsaunders/ether/internal/core"
	"github.com/braedonsaunders/ether/internal/frontend"
	"github.com/braedonsaunders/ether/internal/frontend/kit/quality"
)

const (
	// MaxEnv bounds the listed releases. 0 restores Ether's single stream.
	MaxEnv = "ETHER_STREMIO_MAX"
	// OrderEnv holds regular expressions separated by ";;". Releases whose
	// name matches the first come first, then the second, then the rest.
	OrderEnv = "ETHER_STREMIO_ORDER"
	// HideEnv is a regular expression; matching releases are not listed.
	HideEnv = "ETHER_STREMIO_HIDE"

	defaultMax = 60
	// One call issues at most 128 version handles.
	limitMax = 120
)

// Ether's background refill reuses known answers and never asks an indexer,
// so a title nobody searched before would list nothing. The list therefore
// runs one viewer search for it. Ether charges that search to the share of
// the daily limit it keeps for detail pages.
var (
	waitEmpty   = 18 * time.Second
	waitPartial = 5 * time.Second
	// searchTimeout lets a slow search finish after the answer was sent, so
	// the next opening has the list.
	searchTimeout = 45 * time.Second
	// searchPause is the least time between two searches of one title.
	searchPause = 10 * time.Minute
)

const maxFlights = 512

type flightKey struct {
	title  core.RatingKey
	viewer int64
}

// flight is one title's search. list is written before done closes.
type flight struct {
	started time.Time
	done    chan struct{}
	list    []frontend.ReleaseVariant
}

var (
	flightsMu sync.Mutex
	flights   = map[flightKey]*flight{}
)

type options struct {
	max   int
	order []*regexp.Regexp
	hide  *regexp.Regexp
}

func compile(env, expr string) *regexp.Regexp {
	expr = strings.TrimSpace(expr)
	if expr == "" {
		return nil
	}
	re, err := regexp.Compile("(?i)" + expr)
	if err != nil {
		slog.Warn("ignoring an invalid regular expression", "component", "stremio", "setting", env, "err", err)
		return nil
	}
	return re
}

func readOptions() options {
	o := options{max: defaultMax, hide: compile(HideEnv, os.Getenv(HideEnv))}
	if raw := strings.TrimSpace(os.Getenv(MaxEnv)); raw != "" {
		if n, err := strconv.Atoi(raw); err == nil {
			o.max = min(max(n, 0), limitMax)
		} else {
			slog.Warn("ignoring an invalid number", "component", "stremio", "setting", MaxEnv)
		}
	}
	for _, expr := range strings.Split(os.Getenv(OrderEnv), ";;") {
		if re := compile(OrderEnv, expr); re != nil {
			o.order = append(o.order, re)
		}
	}
	return o
}

// Streams returns one stream for each release the viewer's profile accepts.
// link turns an issued playback path into the address the app opens. Any
// failure returns no extra streams, so the automatic one always stays.
func Streams(ctx context.Context, host *frontend.Host, credential string, plan frontend.PlanRequest, web bool, link func(string) (string, bool)) []any {
	opts := readOptions()
	if opts.max == 0 || host.Editions == nil || host.LazyStreams == nil || plan.Viewer == nil {
		return nil
	}
	source, ok := host.Editions.(frontend.ReleaseChoiceSource)
	if !ok {
		return nil
	}
	handles, ok := host.VersionHandles.(frontend.ProjectedVersionHandles)
	if !ok {
		return nil
	}
	local := frontend.WithLocalResponse(host.Experience.NoProviderWait(ctx))
	detail, err := host.Experience.Item(local, frontend.ItemRequest{Viewer: plan.Viewer, Device: plan.Device, Key: plan.Item, IntroOnly: true})
	if err != nil {
		return nil
	}
	title := detail.Title
	caps := plan.Caps
	// The list describes the sources; bitrate ceilings apply on playback.
	caps.MaxBitrateKbps, caps.DefaultRemoteBitrate = 0, false
	choices := await(ctx, source, frontend.ResolveRequest{Title: &title, Client: caps, User: plan.Viewer})
	choices = arrange(choices, opts)
	if len(choices) == 0 {
		return nil
	}
	ids := make([]string, len(choices))
	for i, v := range choices {
		ids[i] = v.Release.ID
	}
	scope := frontend.VersionScope{Viewer: plan.Viewer, Device: plan.Device, Protocol: plan.Protocol, Caps: plan.Caps}
	issued, err := handles.IssueProjectedVersions(ctx, scope, plan.Item, ids)
	if err != nil {
		slog.Warn("release list unavailable", "component", "stremio", "err", err)
		return nil
	}
	recorder, _ := host.VersionHandles.(frontend.VersionOfferRecorder)
	out := make([]any, 0, len(choices))
	for _, v := range choices {
		handle := issued[v.Release.ID]
		if handle == "" {
			continue
		}
		v.ID = v.Release.ID
		if recorder != nil {
			recorder.RememberVersionOffer(scope, handle, v)
		}
		pick := plan
		pick.Version = handle
		pick.Intent.ExactVersion = true
		// When the picked file is damaged, Ether may open another copy of
		// the same version, never a different one.
		pick.Intent.AllowVersionFallback = true
		path, err := issue(ctx, host, credential, pick, web)
		if err != nil {
			continue
		}
		if url, ok := link(path); ok {
			out = append(out, stream(v, url))
		}
	}
	return out
}

func issue(ctx context.Context, host *frontend.Host, credential string, plan frontend.PlanRequest, web bool) (string, error) {
	if !web {
		return host.LazyStreams.Issue(ctx, credential, plan)
	}
	issuer, ok := host.LazyStreams.(frontend.LazyHLSStreams)
	if !ok {
		return "", frontend.ErrNotAvailable
	}
	return issuer.IssueHLS(ctx, credential, plan, frontend.StreamRequest{Format: frontend.StreamHLS})
}

// search starts the title's search, or returns the one that already ran
// within searchPause. It outlives the request that started it.
func search(ctx context.Context, source frontend.ReleaseChoiceSource, req frontend.ResolveRequest) *flight {
	key := flightKey{req.Title.Key, req.User.ID}
	now := time.Now()
	flightsMu.Lock()
	defer flightsMu.Unlock()
	if f := flights[key]; f != nil && now.Sub(f.started) < searchPause {
		return f
	}
	for k, f := range flights {
		if now.Sub(f.started) >= searchPause {
			delete(flights, k)
		}
	}
	if len(flights) >= maxFlights {
		return nil
	}
	f := &flight{started: now, done: make(chan struct{})}
	flights[key] = f
	title := *req.Title
	req.Title = &title
	go func() {
		defer close(f.done)
		sctx, cancel := context.WithTimeout(context.WithoutCancel(ctx), searchTimeout)
		defer cancel()
		list, err := source.ReleaseChoices(sctx, req, true)
		if err != nil {
			slog.Warn("release search failed", "component", "stremio", "title_key", title.Key, "err", err)
		}
		f.list = list
	}()
	return f
}

// await reads the stored releases. When the title's search is not complete
// it searches once and waits for the answer, up to a limit.
func await(ctx context.Context, source frontend.ReleaseChoiceSource, req frontend.ResolveRequest) []frontend.ReleaseVariant {
	read := func() []frontend.ReleaseVariant {
		list, err := source.ReleaseChoices(frontend.WithLocalResponse(ctx), req, false)
		if err != nil {
			return nil
		}
		return list
	}
	list := read()
	if slices.ContainsFunc(list, func(v frontend.ReleaseVariant) bool { return v.MenuKnown }) {
		return list
	}
	f := search(ctx, source, req)
	if f == nil {
		return list
	}
	limit := waitEmpty
	if len(list) > 0 {
		limit = waitPartial
	}
	timer := time.NewTimer(limit)
	defer timer.Stop()
	select {
	case <-ctx.Done():
		return list
	case <-timer.C:
		return read()
	case <-f.done:
	}
	if latest := read(); len(latest) >= len(f.list) {
		return latest
	}
	return f.list
}

// arrange drops what cannot be listed and groups the rest by the owner's
// order. Inside each group Ether's own ranking is kept.
func arrange(choices []frontend.ReleaseVariant, opts options) []frontend.ReleaseVariant {
	type copyKey struct {
		name string
		size int64
	}
	seen := make(map[copyKey]bool, len(choices))
	out := make([]frontend.ReleaseVariant, 0, len(choices))
	for _, v := range choices {
		id := v.Release.ID
		if v.Auto || id == "" || len(id) > 512 || core.IsAutoVersionSelector(id) || core.IsExplicitVersionSlotSelector(id) ||
			v.Availability == frontend.VersionUnavailable {
			continue
		}
		name := releaseName(v.Release)
		if opts.hide != nil && opts.hide.MatchString(name) {
			continue
		}
		key := copyKey{strings.ToLower(name), v.Release.Size}
		if seen[key] {
			continue
		}
		seen[key] = true
		out = append(out, v)
	}
	group := func(v frontend.ReleaseVariant) int {
		name := releaseName(v.Release)
		for i, re := range opts.order {
			if re.MatchString(name) {
				return i
			}
		}
		return len(opts.order)
	}
	slices.SortStableFunc(out, func(a, b frontend.ReleaseVariant) int { return group(a) - group(b) })
	if len(out) > opts.max {
		out = out[:opts.max]
	}
	return out
}

// indexerTag is the internal id Prowlarr sources carry after their name.
var indexerTag = regexp.MustCompile(`\s*\[[0-9a-f]+:\d+\]$`)

func releaseName(r core.Release) string {
	if r.DisplayName != nil && *r.DisplayName != "" {
		return *r.DisplayName
	}
	return r.Name
}

func resolution(height int) string {
	switch {
	case height >= 2160:
		return "4K"
	case height > 0:
		return fmt.Sprintf("%dp", height)
	}
	return "SD"
}

func stream(v frontend.ReleaseVariant, url string) map[string]any {
	name := "Ether"
	if v.Availability == frontend.VersionInstant || v.Availability == frontend.VersionCached {
		name += " ⚡"
	}
	res := resolution(v.Release.Info.Height)
	name += "\n" + res
	if v.Release.Info.DolbyVision {
		name += " DV"
	} else if v.Release.Info.HDR10 {
		name += " HDR"
	}
	label := v.Label
	if label == "" {
		label = quality.VersionLabel(v.Release, v.Release.Size)
	}
	lines := []string{releaseName(v.Release), label}
	if v.Release.Indexer != "" {
		lines = append(lines, "🔎 "+indexerTag.ReplaceAllString(v.Release.Indexer, ""))
	}
	hints := map[string]any{
		// Lets the app continue a series with the same kind of release.
		"bingeGroup": strings.ToLower("ether-" + res + "-" + v.Release.Info.Group),
	}
	if v.Release.Size > 0 && !v.Release.Info.FullSeason {
		hints["videoSize"] = v.Release.Size
	}
	return map[string]any{"name": name, "description": strings.Join(lines, "\n"), "url": url, "behaviorHints": hints}
}
