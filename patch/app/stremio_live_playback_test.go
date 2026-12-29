//go:build scorecard && !plexparity

package app

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/braedonsaunders/ether/internal/config"
	"github.com/braedonsaunders/ether/internal/core"
	"github.com/braedonsaunders/ether/internal/identity"
	"github.com/braedonsaunders/ether/internal/livetv"
	"github.com/braedonsaunders/ether/internal/mediaproc"
	"github.com/braedonsaunders/ether/internal/startup"
	"github.com/braedonsaunders/ether/internal/transcode"
)

// A virtual channel listed by the mounted Stremio addon plays through both
// links the addon offers, from a 1080p file and with video conversion turned off
// for movies and shows. Only the indexer and download transport are replaced.
func TestStremioLiveChannelPlays(t *testing.T) {
	stub := httptest.NewServer(http.NotFoundHandler())
	defer stub.Close()
	t.Setenv("ETHER_PARITY_TMDB_URL", stub.URL)
	t.Setenv("ETHER_PARITY_PLEXTV_URL", stub.URL)
	// A scorecard build has a frozen clock; the addon asks what is on now.
	t.Setenv("SCORECARD_LIVE_CLOCK", "1")
	ff, err := exec.LookPath("ffmpeg")
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 4*time.Minute)
	defer cancel()
	dir := t.TempDir()
	path := filepath.Join(dir, "canal.mp4")
	if output, err := mediaproc.CommandContext(ctx, 2*time.Minute, ff, "-v", "error", "-f", "lavfi", "-i", "color=size=1920x1080:rate=24", "-f", "lavfi", "-i", "sine=frequency=440:sample_rate=48000", "-t", "120", "-c:v", "libx264", "-preset", "ultrafast", "-g", "48", "-pix_fmt", "yuv420p", "-c:a", "aac", "-movflags", "+faststart", path).CombinedOutput(); err != nil {
		t.Fatalf("gerar vídeo: %v %s", err, output)
	}
	if err = os.Truncate(path, 6<<20); err != nil {
		t.Fatal(err)
	}
	media, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	probe, err := mediaproc.CommandContext(ctx, time.Minute, "ffprobe", "-v", "error", "-print_format", "json", "-show_format", "-show_streams", path).Output()
	if err != nil {
		t.Fatal(err)
	}
	info, err := transcode.ParseProbe(probe)
	if err != nil {
		t.Fatal(err)
	}
	sum := sha256.Sum256(media)
	files, err := json.Marshal([]ScorecardFile{{TMDB: 999, Path: path, Media: info, SHA256: hex.EncodeToString(sum[:]), Info: core.ReleaseInfo{VideoCodec: "h264", AudioCodec: "aac", Container: "mp4", Height: 1080}}})
	if err != nil {
		t.Fatal(err)
	}
	if err = os.WriteFile(filepath.Join(dir, "scorecard-files.json"), files, 0o600); err != nil {
		t.Fatal(err)
	}

	cfg, err := config.Open(dir)
	if err != nil {
		t.Fatal(err)
	}
	if err = cfg.Update(func(c *config.Config) error {
		c.SetupComplete = true
		c.Server.FriendlyName = "Meu servidor"
		c.Frontends = map[string]config.Frontend{"plex": {Enabled: false}}
		c.Catalog.TMDBKey = "fixture"
		c.Transcode.FFmpegPath = ff
		c.Transcode.HWAccel = "none"
		c.Transcode.VideoTranscoding = "off"
		c.Server.MaxStreams = 30
		c.Server.DefaultStreamLimit = 10
		for i := range c.Quality.Profiles {
			c.Quality.Profiles[i].MinSizeMBPerMin = 0
			c.Quality.Profiles[i].MaxSizeMBPerMin = 0
		}
		return nil
	}); err != nil {
		t.Fatal(err)
	}
	var appLog bytes.Buffer
	logger := slog.New(slog.NewTextHandler(&appLog, nil))
	front := newFrontDoor(startup.NewTracker("test", nil), logger)
	listen := cfg.Get().Server
	listen.Port, listen.ConsolePort, listen.BindAddress = 0, 0, "127.0.0.1"
	if err = front.bind(listen, false); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(front.close)
	server := "http://" + front.ln.Addr().String()
	a, err := New(ctx, Options{DataDir: dir, Logger: logger, front: front,
		diskUsage: func() (int64, int64, error) { return 1 << 40, 1 << 39, nil }})
	t.Cleanup(func() {
		if t.Failed() {
			t.Log(appLog.String())
		}
	})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(a.Close)
	local, err := identity.NewLocal(a.db)
	if err != nil {
		t.Fatal(err)
	}
	// Own channels open their titles as the server's owner.
	if _, err = local.CreateOwner(ctx, "canal-owner", "canal-owner-password"); err != nil {
		t.Fatal(err)
	}
	id, err := local.CreateViewer(ctx, "canal-viewer", "canal-password")
	if err != nil {
		t.Fatal(err)
	}
	if err = a.users.RefreshViewers(ctx); err != nil {
		t.Fatal(err)
	}
	title := core.Title{Popularity: 100, VoteCount: 10000, Key: core.MovieKey(999), Type: core.TypeMovie, IDs: core.IDs{TMDB: 999}, Title: "Filme do canal", Year: 2000, ContentRating: "PG-13", Released: time.Date(2000, 1, 1, 0, 0, 0, 0, time.UTC)}
	if err = a.catalog.UpsertTitle(ctx, title, true); err != nil {
		t.Fatal(err)
	}
	if _, err = a.db.ExecContext(ctx, `UPDATE catalog_titles SET detail=1,detail_at=? WHERE key=?`, time.Now().Unix(), int64(title.Key)); err != nil {
		t.Fatal(err)
	}
	channel, err := a.livetv.SaveChannel(ctx, livetv.Channel{ID: "meu-canal", Number: "1", Name: "Meu canal", Kind: "virtual", Enabled: true, Items: []livetv.Item{{Key: title.Key, Title: title.Title, DurationMS: 120000}}})
	if err != nil {
		t.Fatal(err)
	}
	// The whole server runs: its background work builds the schedule.
	runCtx, stop := context.WithCancel(context.Background())
	done := make(chan error, 1)
	go func() { done <- a.Run(runCtx) }()
	t.Cleanup(func() {
		stop()
		if err := <-done; err != nil {
			t.Error(err)
		}
	})
	for !a.tracker.Snapshot().Ready {
		select {
		case <-ctx.Done():
			t.Fatal("o servidor não ficou pronto")
		case err := <-done:
			done <- err
			t.Fatalf("o servidor parou: %v", err)
		case <-time.After(100 * time.Millisecond):
		}
	}
	grants, err := identity.NewGrants(a.db, a.users, time.Hour, nil)
	if err != nil {
		t.Fatal(err)
	}
	token, err := grants.Issue(ctx, id, nil, "stremio", core.Device{ID: "canal-stremio"})
	if err != nil {
		t.Fatal(err)
	}
	if err = a.frontends.control.Toggle(ctx, "stremio", true); err != nil {
		t.Fatal(err)
	}
	client := &http.Client{Timeout: 30 * time.Second}
	t.Cleanup(client.CloseIdleConnections)
	get := func(link string, want int) []byte {
		t.Helper()
		if strings.HasPrefix(link, "/") {
			link = server + "/stremio/" + token + link
		}
		res, err := client.Get(link)
		if err != nil {
			t.Fatal(err)
		}
		defer res.Body.Close()
		body, err := io.ReadAll(res.Body)
		if err != nil || res.StatusCode != want {
			t.Fatalf("GET %s: %d %v %s", link, res.StatusCode, err, body)
		}
		return body
	}

	manifest := get("/manifest.json", 200)
	for _, want := range []string{`"ether-live"`, `"name":"Meu servidor"`, `"name":"Meu servidor Movies"`} {
		if !bytes.Contains(manifest, []byte(want)) {
			t.Fatalf("manifest sem %s: %s", want, manifest)
		}
	}
	var list struct {
		Metas []struct{ ID, Name, Description, Poster string }
	}
	var body []byte
	// The new channel's schedule is built in the background.
	for wait := time.Now().Add(45 * time.Second); ; time.Sleep(time.Second) {
		body = get("/catalog/tv/ether-live.json", 200)
		if err = json.Unmarshal(body, &list); err != nil || len(list.Metas) != 1 || list.Metas[0].Name != channel.Name {
			t.Fatalf("lista: %s %v", body, err)
		}
		if strings.Contains(list.Metas[0].Description, title.Title) {
			break
		}
		if time.Now().After(wait) {
			t.Errorf("canal sem programação: %s", body)
			break
		}
	}
	if list.Metas[0].Poster == "" {
		t.Fatalf("canal sem logotipo: %s", body)
	}
	get(list.Metas[0].Poster, 200)
	get("/meta/tv/"+list.Metas[0].ID+".json", 200)
	var offer struct{ Streams []struct{ Name, URL string } }
	body = get("/stream/tv/"+list.Metas[0].ID+".json", 200)
	if err = json.Unmarshal(body, &offer); err != nil || len(offer.Streams) != 2 || offer.Streams[0].Name != "Meu servidor" || bytes.Contains(body, []byte(token)) {
		t.Fatalf("links: %s %v", body, err)
	}
	for _, stream := range offer.Streams {
		output, err := mediaproc.CommandContext(ctx, time.Minute, "ffprobe", "-v", "error", "-analyzeduration", "2000000", "-probesize", "500000", "-read_intervals", "%+1", "-show_entries", "stream=codec_name", "-of", "json", stream.URL).CombinedOutput()
		if err != nil || !bytes.Contains(output, []byte("h264")) || !bytes.Contains(output, []byte("aac")) {
			t.Errorf("%q não tocou: %v %s", stream.Name, err, output)
			continue
		}
		t.Logf("%q tocou", stream.Name)
	}

	// Losing access closes links that were already handed out.
	if err = a.livetv.SetChannelViewers(ctx, channel.ID, livetv.ChannelViewers{Deny: []int64{id}}); err != nil {
		t.Fatal(err)
	}
	get(offer.Streams[1].URL, 404)
	get("/stream/tv/"+list.Metas[0].ID+".json", 404)
}
