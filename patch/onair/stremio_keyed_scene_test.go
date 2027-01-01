package onair

import (
	"context"
	"image"
	"image/color"
	"log/slog"
	"os"
	"os/exec"
	"path/filepath"
	"testing"

	"github.com/braedonsaunders/ether/internal/core"
	"github.com/braedonsaunders/ether/internal/onair/encode"
	"github.com/braedonsaunders/ether/internal/onair/raster"
	"github.com/braedonsaunders/ether/internal/onair/scene"
	"github.com/braedonsaunders/ether/internal/store"
)

// In a scene of its own, a video without its background colour lies between
// the layers that fill the screen and the others, in the file that airs.
func TestStremioKeyedSceneShowsItsBackground(t *testing.T) {
	ffmpeg, err := exec.LookPath("ffmpeg")
	if err != nil {
		t.Skip("ffmpeg is not installed")
	}
	dir := t.TempDir()
	path := filepath.Join(dir, "card.mp4")
	// A red card on blue that moves 100 pixels a second for three seconds.
	if out, err := exec.CommandContext(t.Context(), ffmpeg, "-loglevel", "error",
		"-f", "lavfi", "-i", "color=c=0x0047bb:s=1280x720:r=30:d=3", "-f", "lavfi", "-i", "color=c=red:s=300x150:r=30:d=3",
		"-filter_complex", "[0:v][1:v]overlay=x='100+100*t':y=500", "-c:v", "libx264", "-pix_fmt", "yuv420p", path).CombinedOutput(); err != nil {
		t.Fatalf("make the video: %v: %s", err, out)
	}
	job := renderJob{
		Scene: StyleScene{Video: &SceneVideo{AssetDigest: "video", Mode: "background", Fit: "cover", KeyGreen: true, KeyColor: "#0047bb", KeyStrength: 60}},
		Doc: scene.Document{V: 1, Moment: "ident", Duration: 4, Poster: 2, Layers: []scene.Layer{
			{ID: "yellow", Type: "rect", X: 0.0, Y: 0.0, W: 1920.0, H: 1080.0, Fill: "#ffff00"},
			{ID: "white", Type: "rect", X: 1500.0, Y: 100.0, W: 300.0, H: 200.0, Fill: "#ffffff"},
		}},
		Bind: raster.Bindings{},
	}
	frames, stop := keyedFrames(t.Context(), ffmpeg, job, encode.VideoInput{Path: path, Fit: "cover"}, 640, 360)
	defer stop()
	near := func(im image.Image, x, y int, want color.RGBA) bool {
		r, g, b, _ := im.At(x, y).RGBA()
		for _, d := range []int{int(r>>8) - int(want.R), int(g>>8) - int(want.G), int(b>>8) - int(want.B)} {
			if d < -30 || d > 30 {
				return false
			}
		}
		return true
	}
	yellow, red, white := color.RGBA{255, 255, 0, 255}, color.RGBA{255, 0, 0, 255}, color.RGBA{255, 255, 255, 255}
	out := filepath.Join(dir, "scene.mp4")
	if err := encode.WithOptions(t.Context(), ffmpeg, func(i int) *image.RGBA {
		im := frames(i)
		// Halves: the picture is 640 wide and the video 1280.
		if i == 0 && (!near(im, 20, 20, yellow) || !near(im, 60, 285, red) || !near(im, 550, 60, white)) {
			t.Errorf("first picture: %v %v %v", im.At(20, 20), im.At(60, 285), im.At(550, 60))
		}
		if i == 75 && (!near(im, 60, 285, yellow) || !near(im, 250, 285, red)) {
			t.Errorf("the card did not move: %v %v", im.At(60, 285), im.At(250, 285))
		}
		if i == 119 && !near(im, 300, 285, red) {
			t.Errorf("the last picture did not stay: %v", im.At(300, 285))
		}
		return im
	}, 120, 30, "", out, encode.Options{Workers: 1, Width: 640, Height: 360}); err != nil {
		t.Fatal(err)
	}
	if st, err := os.Stat(out); err != nil || st.Size() == 0 {
		t.Fatalf("no file: %v", err)
	}
	broken, stop := keyedFrames(t.Context(), ffmpeg, job, encode.VideoInput{Path: filepath.Join(dir, "missing.mp4"), Fit: "cover"}, 640, 360)
	defer stop()
	if err := encode.WithOptions(t.Context(), ffmpeg, broken, 120, 30, "", out, encode.Options{Workers: 1, Width: 640, Height: 360}); err == nil {
		t.Error("a missing video gives a scene without it")
	}
}

// The next programme's artwork behind a keyed video is part of the file, so
// another programme needs another file. Its title is still drawn on air.
func TestStremioKeyedSceneKeepsTheProgrammesArtworkBehind(t *testing.T) {
	db, err := store.Open(t.Context(), t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	svc, err := New(Options{
		DB: db, Dir: t.TempDir(), Logger: slog.Default(),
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
	look := cloneSeededLook(t, svc, "keyed", "Keyed")
	plan := func(keyed bool, title, art string) renderJob {
		t.Helper()
		look.Scenes = []StyleScene{{
			ID: "next", Name: "Next", Role: "upnext", Enabled: true, Weight: 1,
			Video: &SceneVideo{AssetDigest: "video", Mode: "background", Fit: "cover", KeyGreen: keyed},
			Document: scene.Document{V: 1, Moment: "upnext", Duration: 8, Poster: 4, Layers: []scene.Layer{
				{ID: "art", Type: "art", Src: "{next.backdrop}", X: 0.0, Y: 0.0, W: 1920.0, H: 1080.0},
				{ID: "title", Type: "text", Text: "{next.title}", X: 100.0, Y: 300.0, Size: 40.0, Font: "inter", Fill: "#ffffff"},
			}},
		}}
		svc.mu.Lock()
		svc.looks[look.ID] = look
		svc.mu.Unlock()
		job, ok := svc.plan(core.ClipRequest{LookID: look.ID, Moment: "upnext", Bind: map[string]string{"next.title": title}, Art: map[string]string{"next.backdrop": art, "next.poster": "other"}})
		if !ok {
			t.Fatal("the scene has no file, so its video does not air")
		}
		return job
	}
	first := plan(true, "A Film", "one")
	if len(first.Doc.Layers) != 1 || first.Doc.Layers[0].ID != "art" || len(first.Request.Art) != 1 || first.Request.Art["next.backdrop"] != "one" {
		t.Errorf("the file has %+v with %v", first.Doc.Layers, first.Request.Art)
	}
	if plan(true, "Another Film", "one").Hash != first.Hash {
		t.Error("a title needs a new file")
	}
	if plan(true, "A Film", "two").Hash == first.Hash {
		t.Error("the artwork of another programme would air")
	}
	if plain := plan(false, "A Film", "one"); len(plain.Request.Art) != 0 || plain.Hash != plan(false, "B", "two").Hash {
		t.Error("a scene without a transparent colour is made for each programme")
	}
}
