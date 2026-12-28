// Package livechannels lists the viewer's Live TV channels in the Stremio addon.
package livechannels

import (
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"net/url"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/braedonsaunders/ether/internal/frontend"
	"github.com/braedonsaunders/ether/internal/frontend/kit/caps"
	"github.com/braedonsaunders/ether/internal/frontend/kit/streamlist"
)

// Live TV reuses the viewer-filtered lineup every other app gets. Access is
// checked again by the broker when a channel is opened.
const (
	protocol       = "stremio"
	liveType       = "tv"
	liveCatalogID  = "ether-live"
	liveIDPrefix   = "ether:live:"
	catalogWindow  = 100
	maxCatalogSkip = 10000
	maxGroups      = 100
)

type instance struct {
	host   *frontend.Host
	base   func(*http.Request) *url.URL
	device func(string) frontend.Device
	client func(*http.Request) (product, platform string)
}

// Catalogs is the manifest entry for the viewer's channels, if there are any.
func Catalogs(host *frontend.Host, r *http.Request, viewer *frontend.Viewer) []any {
	return (&instance{host: host}).liveCatalogs(r, viewer)
}

// Handler answers the addon's channel requests and leaves the rest to next.
// base is the image URL the addon is reached at, device identifies the install
// link, and client reads the player from the request.
func Handler(host *frontend.Host, base func(*http.Request) *url.URL, device func(string) frontend.Device, client func(*http.Request) (product, platform string), seen func(*http.Request, string, *frontend.Viewer), next http.HandlerFunc) http.Handler {
	i := &instance{host: host, base: base, device: device, client: client}
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		resource, _, _ := strings.Cut(strings.TrimPrefix(strings.TrimPrefix(r.URL.Path, "/"), r.PathValue("credential")+"/"), "/")
		id := strings.TrimSuffix(r.PathValue("id"), ".json")
		channel, named := liveChannelID(r.PathValue("type"), id)
		if !named && (resource != "catalog" || r.PathValue("type") != liveType || id != liveCatalogID) {
			next(w, r)
			return
		}
		credential := r.PathValue("credential")
		viewer, err := host.Identity.Resolve(r.Context(), credential)
		if err != nil || viewer == nil {
			http.Error(w, "Unauthorized", http.StatusUnauthorized)
			return
		}
		seen(r, credential, viewer)
		switch {
		case !strings.HasSuffix(r.URL.Path, ".json"):
			http.NotFound(w, r)
		case !named:
			i.liveCatalog(w, r, credential, viewer)
		case resource == "meta":
			i.liveDetail(w, r, credential, viewer, channel)
		case resource == "stream":
			i.liveStream(w, r, credential, viewer, channel)
		default:
			http.NotFound(w, r)
		}
	})
}

// catalogExtras reads the options from the escaped path, so punctuation in a
// group name is not taken for a separator.
func catalogExtras(r *http.Request) (url.Values, int, error) {
	extra := r.URL.Query()
	if r.PathValue("extra") != "" {
		path := strings.TrimSuffix(r.URL.EscapedPath(), ".json")
		var err error
		if extra, err = url.ParseQuery(path[strings.LastIndex(path, "/")+1:]); err != nil {
			return nil, 0, err
		}
	}
	skip := 0
	if raw := extra.Get("skip"); raw != "" {
		var err error
		if skip, err = strconv.Atoi(raw); err != nil || skip < 0 || skip > maxCatalogSkip {
			return nil, 0, errors.New("invalid skip")
		}
	}
	return extra, skip, nil
}

func writeJSON(w http.ResponseWriter, v any) {
	body, err := json.Marshal(v)
	if err != nil {
		http.Error(w, "Unavailable", http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	_, _ = w.Write(append(body, '\n'))
}

func writeLookupError(w http.ResponseWriter, r *http.Request, err error) {
	if errors.Is(err, frontend.ErrNotFound) || errors.Is(err, frontend.ErrUnauthorized) {
		http.NotFound(w, r)
		return
	}
	http.Error(w, "Unavailable", http.StatusServiceUnavailable)
}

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
	channels, err := live.Channels(frontend.WithLiveApp(r.Context(), protocol), viewer)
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
		slog.Warn("read live channels", "component", protocol, "err", err)
	}
	if len(channels) == 0 {
		return nil
	}
	extras := []any{map[string]any{"name": "search"}, map[string]any{"name": "skip"}}
	var groups []string
	seen := map[string]bool{}
	for _, channel := range channels {
		for _, name := range liveGroups(channel) {
			if !seen[name] && len(groups) < maxGroups {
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

func (i *instance) liveCatalog(w http.ResponseWriter, r *http.Request, credential string, viewer *frontend.Viewer) {
	extra, skip, err := catalogExtras(r)
	if err != nil {
		http.Error(w, "Bad Request", http.StatusBadRequest)
		return
	}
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
		writeLookupError(w, r, err)
		return
	}
	airing := i.liveAiring(r, credential, viewer, []frontend.LiveChannel{channel}, 6*time.Hour)
	meta := i.liveMeta(r, credential, channel, airing[channel.ID])
	meta["behaviorHints"] = map[string]any{"defaultVideoId": meta["id"]}
	writeJSON(w, map[string]any{"meta": meta})
}

// liveAiring reads what is on, and what follows within ahead. The guide is
// optional: a channel whose schedule is still being built is listed without it.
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
	programmes, err := i.host.LiveTV.Guide(frontend.WithGuideInTime(frontend.WithLiveApp(r.Context(), protocol)), viewer, frontend.LiveGuideQuery{
		Device: i.device(credential), Channels: ids, From: now, Until: now.Add(ahead), SkipImages: true})
	if err != nil {
		slog.Warn("read live guide", "component", protocol, "err", err)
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
	base := i.base(r)
	if base == nil || i.host.ImageGrants == nil || len(channel.Images) == 0 {
		return ""
	}
	secret, err := i.host.ImageGrants.Issue(r.Context(), frontend.ImageGrantRequest{
		Credential: credential, Device: i.device(credential), Channel: channel.ID, Image: channel.Images[0]})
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
		writeLookupError(w, r, err)
		return
	}
	if i.host.LazyStreams == nil || i.host.Capabilities == nil || i.host.ClientIP == nil {
		http.Error(w, "Unavailable", http.StatusServiceUnavailable)
		return
	}
	ip, ok := i.host.ClientIP(r)
	base := i.base(r)
	if !ok || base == nil {
		http.Error(w, "Unavailable", http.StatusServiceUnavailable)
		return
	}
	ctx := frontend.WithClientIP(r.Context(), ip)
	device := i.device(credential)
	product, platform := i.client(r)
	web := platform == "Web"
	declaration := caps.DeviceInfo{Protocol: protocol, ClientID: device.ID, Product: product, Platform: platform}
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
	playlist, err := i.host.LazyStreams.Issue(ctx, credential, frontend.PlanRequest{Viewer: viewer, Device: device, Protocol: protocol, Channel: channel.ID,
		Caps: profile.Client, Intent: frontend.PlayIntent{Options: frontend.DecideOptions{DirectPlay: true, DirectStream: true}}})
	if err != nil {
		writeLookupError(w, r, err)
		return
	}
	description := channel.Name
	if text := airingText(i.liveAiring(r, credential, viewer, []frontend.LiveChannel{channel}, time.Minute)[channel.ID]); text != "" {
		description += "\n" + text
	}
	server := streamlist.ServerName(i.host)
	streams := []any{}
	add := func(name, path string) {
		if link, ok := frontend.LazyStreamURL(*base, strings.TrimSuffix(base.Path, "/image/"), path); ok {
			streams = append(streams, map[string]any{"name": name, "description": description, "url": link})
		}
	}
	if continuous, ok := strings.CutSuffix(playlist, "index.m3u8"); ok && !web {
		add(server, continuous+"stream.ts")
		add(server+"\nHLS", playlist)
	} else {
		add(server, playlist)
	}
	writeJSON(w, map[string]any{"streams": streams})
}
