package stremio

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/netip"
	"net/url"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/braedonsaunders/ether/internal/frontend"
	"github.com/braedonsaunders/ether/internal/frontend/frontendtest"
)

type liveLazy struct{ issued []frontend.PlanRequest }

func (l *liveLazy) Issue(_ context.Context, credential string, req frontend.PlanRequest) (string, error) {
	if credential != "grant" || req.Protocol != "stremio" || req.Item != 0 || req.Channel == "" {
		return "", errors.New("wrong scope")
	}
	l.issued = append(l.issued, req)
	return "/sessions/lazy/scoped/live/index.m3u8", nil
}
func (*liveLazy) ServeHTTP(http.ResponseWriter, *http.Request) {}

func liveFixture(t *testing.T, live frontend.LiveTV) (func(path string, headers ...string) (int, string), *liveLazy) {
	t.Helper()
	lazy := &liveLazy{}
	host := frontend.Host{Experience: frontendtest.Experience{}, Sessions: frontendtest.Sessions{}, Capabilities: frontendtest.Capabilities{}, LazyStreams: lazy, LiveTV: live}
	host.Identity = frontendtest.Identity{ResolveFunc: func(_ context.Context, token string) (*frontend.Viewer, error) {
		if token != "grant" {
			return nil, errors.New("invalid")
		}
		return &frontend.Viewer{ID: 7}, nil
	}}
	host.ImageGrants = frontendtest.ImageGrants{IssueFunc: func(_ context.Context, req frontend.ImageGrantRequest) (string, error) {
		return "logo-" + req.Channel, nil
	}}
	host.ClientIP = func(*http.Request) (netip.Addr, bool) { return netip.MustParseAddr("192.168.1.7"), true }
	host.SecurePortalURL = func(context.Context, *http.Request) (string, error) { return "https://ether.example/ether/me", nil }
	host.Config = func() frontend.Settings { return frontend.Settings{"serverName": "Meu servidor"} }
	inst, err := (Frontend{}).Mount(context.Background(), host)
	if err != nil {
		t.Fatal(err)
	}
	return func(path string, headers ...string) (int, string) {
		req := httptest.NewRequest(http.MethodGet, "/stremio/grant/"+path, nil)
		for n := 0; n+1 < len(headers); n += 2 {
			req.Header.Set(headers[n], headers[n+1])
		}
		rec := httptest.NewRecorder()
		inst.Handler().ServeHTTP(rec, req)
		return rec.Code, rec.Body.String()
	}, lazy
}

func liveLineup() frontendtest.LiveTV {
	now := time.Now()
	return frontendtest.LiveTV{
		ChannelsFunc: func(context.Context, *frontend.Viewer) ([]frontend.LiveChannel, error) {
			return []frontend.LiveChannel{
				{ID: "séries/1", Name: "Séries 24h", Groups: []frontend.LiveGroup{{ID: "g", Name: "Meus canais"}}, Images: []frontend.Image{{Path: "logo"}}},
				{ID: "news", Name: "Notícias", Group: "Jornalismo"},
				{ID: "locked", Name: "Bloqueado", PINRequired: true},
			}, nil
		},
		GuideFunc: func(_ context.Context, _ *frontend.Viewer, q frontend.LiveGuideQuery) ([]frontend.LiveProgramme, error) {
			all := []frontend.LiveProgramme{
				{ChannelID: "séries/1", Start: now.Add(time.Hour), End: now.Add(2 * time.Hour), Title: "Filme"},
				{ChannelID: "séries/1", Start: now.Add(-time.Hour), End: now.Add(time.Hour), Title: "Piloto", ShowTitle: "Série", EpisodeTitle: "Piloto", Season: 1, Episode: 2},
			}
			return slices.DeleteFunc(all, func(p frontend.LiveProgramme) bool {
				return !slices.Contains(q.Channels, p.ChannelID) || !p.Start.Before(q.Until) || !p.End.After(q.From)
			}), nil
		},
	}
}

type liveMetas struct {
	Metas []struct{ ID, Type, Name, Description, Poster string }
	Meta  struct {
		ID, Description string
		BehaviorHints   struct{ DefaultVideoID string }
	}
	Streams []struct{ Name, Description, URL string }
}

func decodeLive(t *testing.T, code int, body string) liveMetas {
	t.Helper()
	var out liveMetas
	if err := json.Unmarshal([]byte(body), &out); code != http.StatusOK || err != nil {
		t.Fatalf("resposta %d %v: %s", code, err, body)
	}
	return out
}

func TestLiveChannelsAreListedAndPlayable(t *testing.T) {
	get, lazy := liveFixture(t, liveLineup())
	code, manifest := get("manifest.json")
	if code != http.StatusOK || !strings.Contains(manifest, `"id":"ether-live"`) || !strings.Contains(manifest, `"name":"Meu servidor"`) || !strings.Contains(manifest, `["Meus canais","Jornalismo"]`) {
		t.Fatalf("manifest %d: %s", code, manifest)
	}

	code, body := get("catalog/tv/ether-live.json")
	list := decodeLive(t, code, body).Metas
	if len(list) != 2 || list[0].Name != "Séries 24h" || list[0].Type != "tv" || list[1].Name != "Notícias" {
		t.Fatalf("canais: %+v", list)
	}
	if list[0].Description != "Agora: Série S01E02 · Piloto" || list[0].Poster != "https://ether.example/stremio/image/logo-s%C3%A9ries/1" {
		t.Fatalf("canal: %+v", list[0])
	}

	code, body = get("meta/tv/" + list[0].ID + ".json")
	if meta := decodeLive(t, code, body).Meta; meta.ID != list[0].ID || meta.BehaviorHints.DefaultVideoID != meta.ID ||
		meta.Description != "Agora: Série S01E02 · Piloto\nA seguir: Filme" {
		t.Fatalf("detalhe: %+v", meta)
	}

	const media = "https://ether.example/stremio/sessions/lazy/scoped/live/"
	for _, tc := range []struct {
		name    string
		headers []string
		want    []string
	}{
		{"aplicativo", []string{"User-Agent", "Nuvio/1.0"}, []string{media + "stream.ts", media + "index.m3u8"}},
		{"navegador", []string{"Origin", "https://web.stremio.com", "User-Agent", "Mozilla/5.0"}, []string{media + "index.m3u8"}},
	} {
		code, body = get("stream/tv/"+list[0].ID+".json", tc.headers...)
		var links []string
		for _, stream := range decodeLive(t, code, body).Streams {
			if !strings.HasPrefix(stream.Name, "Meu servidor") {
				t.Fatalf("%s: nome %q", tc.name, stream.Name)
			}
			links = append(links, stream.URL)
		}
		if !slices.Equal(links, tc.want) || strings.Contains(body, "grant") {
			t.Fatalf("%s: %s", tc.name, body)
		}
		if last := lazy.issued[len(lazy.issued)-1]; last.Channel != "séries/1" || !slices.Equal(last.Caps.HLSContainers, []string{"mpegts"}) {
			t.Fatalf("%s pediu %+v", tc.name, last)
		}
	}
}

func TestLiveChannelFilters(t *testing.T) {
	lineup := liveLineup()
	many := lineup
	many.ChannelsFunc = func(context.Context, *frontend.Viewer) ([]frontend.LiveChannel, error) {
		channels := make([]frontend.LiveChannel, 130)
		for n := range channels {
			channels[n] = frontend.LiveChannel{ID: fmt.Sprint(n), Name: fmt.Sprintf("Canal %d", n)}
		}
		return channels, nil
	}
	for _, tc := range []struct {
		live  frontend.LiveTV
		extra string
		first string
		count int
	}{
		{lineup, "search=" + url.PathEscape("NOTÍ"), "Notícias", 1},
		{lineup, "genre=" + url.PathEscape("Meus canais"), "Séries 24h", 1},
		{lineup, "search=nada", "", 0},
		{lineup, "skip=2", "", 0},
		{many, "skip=0", "Canal 0", 100},
		{many, "skip=100", "Canal 100", 30},
	} {
		get, _ := liveFixture(t, tc.live)
		code, body := get("catalog/tv/ether-live/" + tc.extra + ".json")
		list := decodeLive(t, code, body).Metas
		if len(list) != tc.count || (tc.count > 0 && list[0].Name != tc.first) {
			t.Fatalf("%s: %d canais %s", tc.extra, len(list), body)
		}
	}
}

func TestLiveChannelsRespectAccess(t *testing.T) {
	get, lazy := liveFixture(t, liveLineup())
	channel := func(id string) string { return "ether:live:" + base64.RawURLEncoding.EncodeToString([]byte(id)) }
	for _, id := range []string{channel("locked"), channel("outro"), channel(""), "ether:live:!!"} {
		for _, resource := range []string{"meta/tv/", "stream/tv/"} {
			if code, body := get(resource + id + ".json"); code != http.StatusNotFound {
				t.Fatalf("%s%s: %d %s", resource, id, code, body)
			}
		}
	}
	if len(lazy.issued) != 0 {
		t.Fatalf("links criados sem acesso: %+v", lazy.issued)
	}

	hidden, broken := liveLineup(), liveLineup()
	hidden.VisibleToFunc = func(context.Context, *frontend.User) bool { return false }
	broken.ChannelsFunc = func(context.Context, *frontend.Viewer) ([]frontend.LiveChannel, error) {
		return nil, errors.New("falha")
	}
	for name, live := range map[string]frontend.LiveTV{"sem TV": nil, "sem acesso": hidden, "falha": broken} {
		get, _ := liveFixture(t, live)
		if code, body := get("manifest.json"); code != http.StatusOK || strings.Contains(body, "ether-live") {
			t.Fatalf("%s: %d %s", name, code, body)
		}
	}
}
