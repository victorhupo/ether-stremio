package livetv

import (
	"bytes"
	"context"
	"os/exec"
	"path/filepath"
	"testing"
	"time"

	"github.com/braedonsaunders/ether/internal/core"
	"github.com/braedonsaunders/ether/internal/onair"
	"github.com/braedonsaunders/ether/internal/onair/raster"
	"github.com/braedonsaunders/ether/internal/onair/scene"
	"github.com/braedonsaunders/ether/internal/transcode"
)

// The same pictures as in web/src/pages/livetv/onair/green-key.test.ts.
func TestStremioGreenKey(t *testing.T) {
	for name, c := range map[string]struct{ in, want [4]byte }{
		"screen":        {[4]byte{0, 177, 64, 255}, [4]byte{0, 0, 0, 0}},
		"pure green":    {[4]byte{0, 255, 0, 255}, [4]byte{0, 0, 0, 0}},
		"white":         {[4]byte{255, 255, 255, 255}, [4]byte{255, 255, 255, 255}},
		"black noise":   {[4]byte{0, 12, 2, 255}, [4]byte{0, 12, 2, 255}},
		"yellow":        {[4]byte{255, 255, 0, 255}, [4]byte{255, 255, 0, 255}},
		"cyan":          {[4]byte{0, 200, 220, 255}, [4]byte{0, 200, 220, 255}},
		"edge of white": {[4]byte{160, 255, 160, 255}, [4]byte{103, 121, 103, 165}},
	} {
		got := make([]byte, 4)
		keyGreen(got, c.in[:])
		if !bytes.Equal(got, c.want[:]) {
			t.Errorf("%s: %v became %v, want %v", name, c.in, got, c.want)
		}
	}
}

type animatedGraphics struct {
	overlayAlwaysGraphics
	doc   scene.Document
	video *onair.OverlayVideo
}

func (g animatedGraphics) Overlay(context.Context, core.ClipRequest) (scene.Document, raster.Bindings, bool) {
	return g.doc, raster.Bindings{}, true
}

func (g animatedGraphics) OverlayVideo(context.Context, core.ClipRequest) (onair.OverlayVideo, bool) {
	if g.video == nil {
		return onair.OverlayVideo{}, false
	}
	return *g.video, true
}

func waitForPictures(t *testing.T, m *animatedOverlay) {
	t.Helper()
	for deadline := time.Now().Add(80 * time.Second); time.Now().Before(deadline); time.Sleep(20 * time.Millisecond) {
		m.mu.Lock()
		ready, still := len(m.reel.pictures) > 0, m.still
		m.mu.Unlock()
		if still {
			t.Fatal("the lower third stayed still")
		}
		if ready {
			return
		}
	}
	t.Fatal("the lower third took too long")
}

// A green video in a lower third plays over the programme: the programme shows
// where the video is green, the scene's layers move on top, and the pictures
// are gone once the showing is over.
func TestStremioLowerThirdPlaysOverTheProgramme(t *testing.T) {
	ffmpeg, err := exec.LookPath("ffmpeg")
	if err != nil {
		t.Skip("ffmpeg is not installed")
	}
	path := filepath.Join(t.TempDir(), "card.mp4")
	// A red card on green, moving 100 pixels a second for three seconds.
	cmd := exec.CommandContext(t.Context(), ffmpeg, "-loglevel", "error",
		"-f", "lavfi", "-i", "color=c=0x00b140:s=1280x720:r=30:d=3", "-f", "lavfi", "-i", "color=c=red:s=300x150:r=30:d=3",
		"-filter_complex", "[0:v][1:v]overlay=x='100+100*t':y=500", "-c:v", "libx264", "-pix_fmt", "yuv420p", path)
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("make the video: %v: %s", err, out)
	}
	doc, err := scene.Decode([]byte(`{"v":1,"moment":"lowerthird","duration":8,"poster":4,"slots":[],"layers":[{"id":"title","type":"rect","x":900,"y":100,"w":200,"h":100,"fill":"#ffffff","opacity":{"keys":[[0,0],[1,1],[7,1],[8,0]]}}],"post":[]}`))
	if err != nil {
		t.Fatal(err)
	}
	now := time.Date(2026, 12, 29, 20, 0, 0, 0, time.UTC)
	graphics := animatedGraphics{doc: doc, video: &onair.OverlayVideo{FFmpeg: ffmpeg, Path: path, Fit: "cover", KeyGreen: true}}
	s := testService(t, Options{Graphics: graphics, Now: func() time.Time { return now }})
	c := testChannel()
	c.Look = &ChannelLook{LookID: "clean", Overlays: "always"}
	f := transcode.RawFormat{Width: 1280, Height: 720, FPSNum: 30, FPSDen: 1, PixelFormat: "yuv420p"}
	planner := &scheduleBroadcastPlanner{s: s, channel: c, format: f}
	programme := Programme{ID: "one", Start: now.Add(10 * time.Second), End: now.Add(time.Hour), Item: Item{Key: core.MovieKey(1)}}

	began := time.Now()
	overlays := planner.prepareProgrammeOverlays(t.Context(), programme, nil)
	if overlays == nil || overlays.motion == nil {
		t.Fatal("no animated lower third")
	}
	overlays.bug = nil
	waitForPictures(t, overlays.motion)
	took := time.Since(began)
	size := 0
	for i, picture := range overlays.motion.reel.pictures {
		if i == 0 || picture != overlays.motion.reel.pictures[i-1] {
			size += picture.size()
		}
	}
	t.Logf("%d pictures, %.1f MB, ready in %s", len(overlays.motion.reel.pictures), float64(size)/1e6, took)
	if took > overlayLead {
		t.Fatalf("ready only after %s", took)
	}
	if size > overlayBudget {
		t.Fatalf("%d bytes of pictures", size)
	}

	air := func(age time.Duration) func(x, y int) (int, int) {
		frame := bytes.Repeat([]byte{100}, 1280*720)
		frame = append(frame, bytes.Repeat([]byte{128}, 1280*720/2)...)
		overlays.blend(frame, f, programme.Start.Add(age), programme.Start, programme.End)
		return func(x, y int) (int, int) {
			return int(frame[y*1280+x]), int(frame[1280*720+640*360+y/2*640+x/2])
		}
	}
	at := air(300 * time.Millisecond)
	if _, v := at(150, 575); v < 145 {
		t.Errorf("the card is missing at the start (V %d)", v)
	}
	at = air(2 * time.Second)
	if y, v := at(150, 575); y != 100 || v != 128 {
		t.Errorf("the programme is hidden behind the moved card (Y %d, V %d)", y, v)
	}
	if y, v := at(20, 20); y != 100 || v != 128 {
		t.Errorf("green was not removed (Y %d, V %d)", y, v)
	}
	if _, v := at(450, 575); v < 200 {
		t.Errorf("the card did not move (V %d)", v)
	}
	if y, _ := at(650, 100); y < 225 {
		t.Errorf("the scene's layer is missing (Y %d)", y)
	}
	at = air(6 * time.Second)
	if _, v := at(550, 575); v < 200 {
		t.Errorf("the card is gone after the end of its video (V %d)", v)
	}

	began = time.Now()
	for i := range 240 {
		air(time.Duration(i) * 33 * time.Millisecond)
	}
	perFrame := time.Since(began) / 240
	t.Logf("%s per picture on air", perFrame)
	if perFrame > 15*time.Millisecond {
		t.Errorf("drawing takes %s per picture", perFrame)
	}

	air(9 * time.Second)
	if len(overlays.motion.reel.pictures) != 0 {
		t.Error("pictures were kept after the showing")
	}
	// The second showing, at half the programme, is prepared just before it.
	half := programme.End.Sub(programme.Start) / 2
	air(half - 30*time.Second)
	waitForPictures(t, overlays.motion)
	at = air(half + 2*time.Second)
	if _, v := at(450, 575); v < 200 {
		t.Errorf("the card is missing at the second showing (V %d)", v)
	}
}

// A showing that starts before the pictures are ready is still to its end.
func TestStremioLowerThirdStaysStillWhenLate(t *testing.T) {
	m := &animatedOverlay{life: t.Context(), span: 8 * time.Second, still: true}
	if _, _, animated := m.at(100*time.Millisecond, time.Minute); animated {
		t.Fatal("animated without pictures")
	}
	card := &videoOverlay{a: []byte{255}}
	m.reel = overlayReel{pictures: []*videoOverlay{card, nil}, fps: 0.25}
	if _, _, animated := m.at(time.Second, time.Minute); animated {
		t.Fatal("a still showing began to move halfway")
	}
	m.at(9*time.Second, time.Hour)
	m.reel = overlayReel{pictures: []*videoOverlay{card, nil}, fps: 0.25}
	if picture, fade, animated := m.at(time.Second, time.Minute); !animated || picture != card || fade != 255 {
		t.Fatalf("the next showing does not move: %v %d %v", picture, fade, animated)
	}
}

// Large pictures lose rate, not the limit on memory.
func TestStremioLowerThirdMemory(t *testing.T) {
	doc, err := scene.Decode([]byte(`{"v":1,"moment":"lowerthird","duration":8,"poster":4,"slots":[],"layers":[{"id":"title","type":"rect","x":{"keys":[[0,0],[8,400]]},"y":500,"w":1200,"h":300,"fill":"#ffffff"}],"post":[]}`))
	if err != nil {
		t.Fatal(err)
	}
	m := &animatedOverlay{doc: doc, span: 8 * time.Second, format: transcode.RawFormat{Width: 1280, Height: 720, FPSNum: 60, FPSDen: 1}}
	reel, err := m.make(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	if reel.fps != 15 || len(reel.pictures) != 120 || !reel.moves() {
		t.Fatalf("%d pictures at %v per second", len(reel.pictures), reel.fps)
	}
}
