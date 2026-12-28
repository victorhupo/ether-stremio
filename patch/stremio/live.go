package stremio

import (
	"encoding/base64"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"net/url"
	"slices"
	"strings"
	"time"

	"github.com/braedonsaunders/ether/internal/frontend"
	"github.com/braedonsaunders/ether/internal/frontend/kit/caps"
)

// Live TV reuses the viewer-filtered lineup every other app gets. Access is
// checked again by the broker when a channel is opened.
const (
	liveType      = "tv"
	liveCatalogID = "ether-live"
	liveIDPrefix  = catalogKeyPrefix + "live:"
)

func liveMetaID(channelID string) string {
	return liveIDPrefix + base64.RawURLEncoding.EncodeToString([]byte(channelID))
}

// liveChannelID returns the channel a Stremio id names, if it names one.
func liveChannelID(typ, id string) (string, bool) {
	encoded, ok := strings.CutPrefix(id, liveIDPrefix)
	if !ok || typ != liveType {
		return "", false
	}
	raw, err := base64.RawURLEncoding.Strict().DecodeString(encoded)
	return string(raw), err == nil && len(raw) > 0
}

func (i *instance) liveChannels(r *http.Request, viewer *frontend.Viewer) ([]frontend.LiveChannel, error) {
	live := i.host.LiveTV
	if live == nil || !live.Enabled() || !live.VisibleTo(r.Context(), viewer) {
		return nil, nil
	}
	channels, err := live.Channels(frontend.WithLiveApp(r.Context(), "stremio"), viewer)
	if err != nil {
		return nil, err
	}
	return slices.DeleteFunc(slices.Clone(channels), func(c frontend.LiveChannel) bool {
		return c.ID == "" || c.PINRequired
	}), nil
}

func (i *instance) liveChannel(r *http.Request, viewer *frontend.Viewer, id string) (frontend.LiveChannel, error) {
	channels, err := i.liveChannels(r, viewer)
	if err != nil {
		return frontend.LiveChannel{}, err
	}
	for _, channel := range channels {
		if channel.ID == id {
			return channel, nil
		}
	}
	return frontend.LiveChannel{}, frontend.ErrNotFound
}

func liveGroups(channel frontend.LiveChannel) []string {
	var names []string
	for _, group := range channel.Groups {
		if name := strings.TrimSpace(group.Name); name != "" {
			names = append(names, name)
		}
	}
	if name := strings.TrimSpace(channel.Group); len(names) == 0 && name != "" {
		names = append(names, name)
	}
	return names
}

// liveCatalogs declares the channel list when the viewer has channels. A
// Live TV failure leaves films and series available.
func (i *instance) liveCatalogs(r *http.Request, viewer *frontend.Viewer) []any {
	channels, err := i.liveChannels(r, viewer)
	if err != nil {
		slog.Warn("read live channels", "component", "stremio", "err", err)
	}
	if len(channels) == 0 {
		return nil
	}
	extras := []any{map[string]any{"name": "search"}, map[string]any{"name": "skip"}}
	var groups []string
	seen := map[string]bool{}
	for _, channel := range channels {
		for _, name := range liveGroups(channel) {
			if !seen[name] && len(groups) < maxGenreOptions {
				seen[name] = true
				groups = append(groups, name)
			}
		}
	}
	if len(groups) > 0 {
		extras = append(extras, map[string]any{"name": "genre", "options": groups})
	}
	return []any{map[string]any{"type": liveType, "id": liveCatalogID, "name": "Canais ao vivo", "extra": extras}}
}

func (i *instance) liveCatalog(w http.ResponseWriter, r *http.Request, credential string, viewer *frontend.Viewer, extra url.Values, skip int) {
	channels, err := i.liveChannels(r, viewer)
	if err != nil {
		http.Error(w, "Unavailable", http.StatusServiceUnavailable)
		return
	}
	search, group := strings.ToLower(strings.TrimSpace(extra.Get("search"))), extra.Get("genre")
	channels = slices.DeleteFunc(channels, func(c frontend.LiveChannel) bool {
		return !strings.Contains(strings.ToLower(c.Name), search) || (group != "" && !slices.Contains(liveGroups(c), group))
	})
	channels = channels[min(skip, len(channels)):]
	channels = channels[:min(catalogWindow, len(channels))]
	airing := i.liveAiring(r, credential, viewer, channels, time.Minute)
	r = i.prepareLiveLogos(r, credential, channels)
	metas := make([]map[string]any, 0, len(channels))
	for _, channel := range channels {
		metas = append(metas, i.liveMeta(r, credential, channel, airing[channel.ID]))
	}
	writeJSON(w, map[string]any{"metas": metas})
}

func (i *instance) liveDetail(w http.ResponseWriter, r *http.Request, credential string, viewer *frontend.Viewer, id string) {
	channel, err := i.liveChannel(r, viewer, id)
	if err != nil {
		writeMetaLookupError(w, r, err)
		return
	}
	airing := i.liveAiring(r, credential, viewer, []frontend.LiveChannel{channel}, 6*time.Hour)
	meta := i.liveMeta(r, credential, channel, airing[channel.ID])
	meta["behaviorHints"] = map[string]any{"defaultVideoId": meta["id"]}
	writeJSON(w, map[string]any{"meta": meta})
}

// liveAiring reads what is on, and what follows within ahead. The guide is
// optional: without it a channel is still listed and playable.
func (i *instance) liveAiring(r *http.Request, credential string, viewer *frontend.Viewer, channels []frontend.LiveChannel, ahead time.Duration) map[string][]frontend.LiveProgramme {
	out := map[string][]frontend.LiveProgramme{}
	if len(channels) == 0 {
		return out
	}
	ids := make([]string, 0, len(channels))
	for _, channel := range channels {
		ids = append(ids, channel.ID)
	}
	now := time.Now().UTC()
	programmes, err := i.host.LiveTV.Guide(frontend.WithLiveApp(r.Context(), "stremio"), viewer, frontend.LiveGuideQuery{
		Device: deviceFor(credential), Channels: ids, From: now, Until: now.Add(ahead), SkipImages: true})
	if err != nil {
		slog.Warn("read live guide", "component", "stremio", "err", err)
		return out
	}
	for _, programme := range programmes {
		if programme.End.After(now) {
			out[programme.ChannelID] = append(out[programme.ChannelID], programme)
		}
	}
	for _, list := range out {
		slices.SortStableFunc(list, func(a, b frontend.LiveProgramme) int { return a.Start.Compare(b.Start) })
	}
	return out
}

func programmeName(p frontend.LiveProgramme) string {
	if p.ShowTitle == "" {
		return p.Title
	}
	name := p.ShowTitle
	if p.Season > 0 && p.Episode > 0 {
		name += fmt.Sprintf(" S%02dE%02d", p.Season, p.Episode)
	}
	if p.EpisodeTitle != "" && p.EpisodeTitle != p.ShowTitle {
		name += " · " + p.EpisodeTitle
	}
	return name
}

func airingText(programmes []frontend.LiveProgramme) string {
	var lines []string
	now := time.Now()
	for _, programme := range programmes {
		name := programmeName(programme)
		if name == "" {
			continue
		}
		if !programme.Start.After(now) {
			if len(lines) == 0 {
				lines = append(lines, "Agora: "+name)
			}
			continue
		}
		lines = append(lines, "A seguir: "+name)
		break
	}
	return strings.Join(lines, "\n")
}

func (i *instance) prepareLiveLogos(r *http.Request, credential string, channels []frontend.LiveChannel) *http.Request {
	batch, ok := i.host.ImageGrants.(frontend.ChannelArtworkGrantBatch)
	if !ok {
		return r
	}
	var ids []string
	for _, channel := range channels {
		if len(channel.Images) > 0 {
			ids = append(ids, channel.ID)
		}
	}
	if len(ids) == 0 {
		return r
	}
	ctx, err := batch.PrepareChannelArtwork(r.Context(), credential, ids)
	if err != nil {
		return r
	}
	return r.WithContext(ctx)
}

func (i *instance) liveLogo(r *http.Request, credential string, channel frontend.LiveChannel) string {
	base := i.imageBase(r)
	if base == nil || i.host.ImageGrants == nil || len(channel.Images) == 0 {
		return ""
	}
	secret, err := i.host.ImageGrants.Issue(r.Context(), frontend.ImageGrantRequest{
		Credential: credential, Device: deviceFor(credential), Channel: channel.ID, Image: channel.Images[0]})
	if err != nil {
		return ""
	}
	base.Path += secret
	return base.String()
}

func (i *instance) liveMeta(r *http.Request, credential string, channel frontend.LiveChannel, programmes []frontend.LiveProgramme) map[string]any {
	meta := map[string]any{"id": liveMetaID(channel.ID), "type": liveType, "name": channel.Name, "posterShape": "square"}
	if text := airingText(programmes); text != "" {
		meta["description"] = text
	}
	if groups := liveGroups(channel); len(groups) > 0 {
		meta["genres"] = groups
	}
	if logo := i.liveLogo(r, credential, channel); logo != "" {
		meta["poster"], meta["logo"] = logo, logo
	}
	return meta
}

// liveStream offers a channel without tuning it; the first media request does.
// A playback link lasts one hour. The continuous stream is a single request,
// so it outlives the link. The HLS playlist is requested again and again and
// ends with it: browsers need it, other players only get it as a second choice.
func (i *instance) liveStream(w http.ResponseWriter, r *http.Request, credential string, viewer *frontend.Viewer, id string) {
	channel, err := i.liveChannel(r, viewer, id)
	if err != nil {
		writeMetaLookupError(w, r, err)
		return
	}
	ip, ok := i.host.ClientIP(r)
	base := i.imageBase(r)
	if !ok || base == nil {
		http.Error(w, "Unavailable", http.StatusServiceUnavailable)
		return
	}
	ctx := frontend.WithClientIP(r.Context(), ip)
	device := deviceFor(credential)
	product, platform := streamClient(r)
	web := platform == "Web"
	declaration := caps.DeviceInfo{Protocol: "stremio", ClientID: device.ID, Product: product, Platform: platform}
	if web {
		declaration.VideoCodecs = []string{"h264"}
		declaration.AudioCodecs = []string{"aac"}
	}
	profile, err := i.host.Capabilities.Build(ctx, frontend.CapabilityRequest{Viewer: viewer, Device: declaration, UserAgent: r.UserAgent()})
	if err != nil {
		http.Error(w, "Unavailable", http.StatusServiceUnavailable)
		return
	}
	profile.Client.HLSContainers = []string{"mpegts"}
	playlist, err := i.host.LazyStreams.Issue(ctx, credential, frontend.PlanRequest{Viewer: viewer, Device: device, Protocol: "stremio", Channel: channel.ID,
		Caps: profile.Client, Intent: frontend.PlayIntent{Options: frontend.DecideOptions{DirectPlay: true, DirectStream: true}}})
	if err != nil {
		if errors.Is(err, frontend.ErrNotFound) || errors.Is(err, frontend.ErrUnauthorized) {
			http.NotFound(w, r)
			return
		}
		http.Error(w, "Unavailable", http.StatusServiceUnavailable)
		return
	}
	description := channel.Name
	if text := airingText(i.liveAiring(r, credential, viewer, []frontend.LiveChannel{channel}, time.Minute)[channel.ID]); text != "" {
		description += "\n" + text
	}
	streams := []any{}
	add := func(name, path string) {
		if link, ok := frontend.LazyStreamURL(*base, strings.TrimSuffix(base.Path, "/image/"), path); ok {
			streams = append(streams, map[string]any{"name": name, "description": description, "url": link})
		}
	}
	if continuous, ok := strings.CutSuffix(playlist, "index.m3u8"); ok && !web {
		add("Ether", continuous+"stream.ts")
		add("Ether\nHLS", playlist)
	} else {
		add("Ether", playlist)
	}
	writeJSON(w, map[string]any{"streams": streams})
}
