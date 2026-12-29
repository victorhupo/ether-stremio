package onair

import (
	"bytes"
	"context"
	"log/slog"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/braedonsaunders/ether/internal/core"
	"github.com/braedonsaunders/ether/internal/onair/raster"
	"github.com/braedonsaunders/ether/internal/onair/scene"
	"github.com/braedonsaunders/ether/internal/store"
)

// A scene whose text mixes with the video behind it keeps that video on air,
// and the text changes the video's colours.
func TestStremioSceneMixesWithItsVideo(t *testing.T) {
	ctx := t.Context()
	db, err := store.Open(ctx, t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	dir := t.TempDir()
	svc, err := New(Options{
		DB: db, Dir: dir, Logger: slog.Default(),
		Upcoming: func(context.Context) []core.ClipRequest { return nil },
		Render: func(_ context.Context, _ scene.Document, _ raster.Bindings, out string) error {
			return os.WriteFile(out, []byte("mp4"), 0o600)
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	svc.Start()
	defer svc.Close()
	look := cloneSeededLook(t, svc, "over-video", "Over video")
	look.Scenes = []StyleScene{{
		ID: "next", Name: "Next", Role: "upnext", Enabled: true, Weight: 1,
		Video: &SceneVideo{AssetDigest: "video", Mode: "background", Fit: "cover"},
		Document: scene.Document{V: 1, Moment: "upnext", Duration: 8, Poster: 4, Layers: []scene.Layer{
			{ID: "dark", Type: "rect", X: 0.0, Y: 0.0, W: 960.0, H: 1080.0, Fill: "#808080", Blend: "multiply"},
			{ID: "white", Type: "rect", X: 960.0, Y: 0.0, W: 480.0, H: 1080.0, Fill: "#ffffff", Blend: "multiply"},
			{ID: "title", Type: "text", Text: "{next.title}", X: 100.0, Y: 300.0, Size: 40.0, Font: "inter", Fill: "#ffffff"},
		}},
	}}
	svc.mu.Lock()
	svc.looks[look.ID] = look
	svc.mu.Unlock()
	request := core.ClipRequest{LookID: look.ID, Moment: "upnext", Bind: map[string]string{"next.title": "A Film"}}
	job, ok := svc.plan(request)
	if !ok || !job.overVideo() || scene.Blends(job.Doc.Layers) || scene.HasLiveSlots(job.Doc) {
		t.Fatalf("the video is not in a reusable base (%v)", ok)
	}
	path := filepath.Join(dir, "base.mp4")
	if err := os.WriteFile(path, []byte("base"), 0o600); err != nil {
		t.Fatal(err)
	}
	svc.mu.Lock()
	svc.cache[job.Hash] = entry{Ref: core.ClipRef{Hash: job.Hash, Duration: 8 * time.Second, Path: path}, Size: 4, Used: time.Now()}
	svc.mu.Unlock()

	const w, h = 320, 180
	video := append(bytes.Repeat([]byte{150}, w*h), append(bytes.Repeat([]byte{110}, w*h/4), bytes.Repeat([]byte{150}, w*h/4)...)...)
	stream, mode, err := svc.OpenMoment(ctx, request, w, h, 30, 1, false, func(context.Context, string, bool) (FrameReader, error) {
		return &plateReader{pixels: video, remaining: -1}, nil
	})
	if err != nil || mode != "split-cached" {
		t.Fatalf("mode %q: %v", mode, err)
	}
	defer stream.Close()
	frame := make([]byte, len(video))
	if _, err := stream.ReadFrame(frame); err != nil {
		t.Fatal(err)
	}
	const y = 100
	if got := frame[y*w+20]; got < 78 || got > 90 {
		t.Errorf("half as much light gives Y %d", got)
	}
	chroma := w*h + y/2*w/2
	if u, v := frame[chroma+10], frame[chroma+w*h/4+10]; u < 115 || u > 123 || v < 135 || v > 143 {
		t.Errorf("the darker video lost its colour: U %d, V %d", u, v)
	}
	for name, x := range map[string]int{"white": 200, "no layer": 300} {
		if frame[y*w+x] != 150 || frame[chroma+x/2] != 110 || frame[chroma+w*h/4+x/2] != 150 {
			t.Errorf("%s: the video changed", name)
		}
	}
}

// Layers too slow for the channel stop mixing first, and then stop moving.
func TestStremioSlowLayersAreSimplified(t *testing.T) {
	doc := scene.Document{V: 1, Moment: "upnext", Duration: 8, Poster: 4, Layers: []scene.Layer{{ID: "title", Type: "rect", Fill: "#808080", Blend: "multiply"}}}
	// No drawing keeps up with this many pictures a second.
	m := &MomentStream{width: 32, height: 18, fpsNum: 1_000_000_000, fpsDen: 1, loop: true, baseReader: &plateReader{pixels: bytes.Repeat([]byte{128}, 32*18*3/2), remaining: -1}, overlayDoc: &doc}
	frame := make([]byte, 32*18*3/2)
	for i := range 2 * overlayWindow {
		if _, err := m.ReadFrame(frame); err != nil {
			t.Fatal(err)
		}
		if plain := i+1 >= overlayWindow; m.mixer.plain != plain {
			t.Fatalf("picture %d: mixing stopped is %v", i, m.mixer.plain)
		}
	}
	if !m.mixer.held {
		t.Error("slow layers still move")
	}
}
