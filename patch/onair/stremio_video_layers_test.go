package onair

import (
	"context"
	"encoding/binary"
	"image"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/braedonsaunders/ether/internal/core"
	"github.com/braedonsaunders/ether/internal/onair/raster"
	"github.com/braedonsaunders/ether/internal/onair/scene"
)

// cardVideo uploads a red card on blue, 1280 by 720, that moves 100 pixels a
// second to the right for three seconds, with a tone.
func cardVideo(t *testing.T, s *Service, ffmpeg string) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "card.mp4")
	if out, err := exec.CommandContext(t.Context(), ffmpeg, "-nostdin", "-loglevel", "error",
		"-f", "lavfi", "-i", "color=c=0x0047bb:s=1280x720:r=30:d=3", "-f", "lavfi", "-i", "color=c=red:s=300x150:r=30:d=3",
		"-f", "lavfi", "-i", "sine=frequency=440:duration=3",
		"-filter_complex", "[0:v][1:v]overlay=x='100+100*t':y=500[v]", "-map", "[v]", "-map", "2:a",
		"-c:v", "libx264", "-pix_fmt", "yuv420p", "-c:a", "aac", path).CombinedOutput(); err != nil {
		t.Fatalf("make the video: %v: %s", err, out)
	}
	b, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	a, err := s.putAsset(t.Context(), "card", "video", "", "video/mp4", b)
	if err != nil {
		t.Fatal(err)
	}
	return a.Digest
}

func videoLayerJob(digest string) renderJob {
	return renderJob{
		Scene: StyleScene{ID: "s", Role: "ident"},
		Doc: scene.Document{V: 1, Moment: "ident", Duration: 4, Poster: 2, Layers: []scene.Layer{
			{ID: "behind", Type: "rect", X: 200.0, Y: 200.0, W: 600.0, H: 400.0, Fill: "#ffff00"},
			{
				ID: "film", Type: "video", Src: digest, X: 100.0, Y: 100.0, W: 1280.0, H: 720.0, Start: 1,
				Video: &scene.VideoFile{Offset: 1, Sound: true, KeyGreen: true, KeyColor: "#0047bb", KeyStrength: 60},
			},
			{ID: "front", Type: "rect", X: 400.0, Y: 600.0, W: 50.0, H: 150.0, Fill: "#ffffff"},
		}},
		Bind: raster.Bindings{},
	}
}

func colorNear(pix []byte, want [3]int) bool {
	for c, v := range want {
		if d := int(pix[c]) - v; d < -40 || d > 40 {
			return false
		}
	}
	return true
}

// The file that airs has the video between the layers behind it and in front,
// without its background colour, where and when the layer says.
func TestStremioVideoLayerAirs(t *testing.T) {
	ffmpeg, err := exec.LookPath("ffmpeg")
	if err != nil {
		t.Skip("ffmpeg is not installed")
	}
	s := testService(t, Options{FFmpeg: func() string { return ffmpeg }})
	digest := cardVideo(t, s, ffmpeg)
	yellow, red, white, black, blue := [3]int{255, 255, 0}, [3]int{255, 0, 0}, [3]int{255, 255, 255}, [3]int{}, [3]int{0, 71, 187}
	type spot struct {
		x, y int // in the scene's points
		want [3]int
	}
	air := func(name string, job renderJob, width int, spots map[string][]spot) string {
		t.Helper()
		job.Hash = name
		began := time.Now()
		if err := s.execute(t.Context(), job); err != nil {
			t.Fatalf("%s: %v", name, err)
		}
		t.Logf("%s: %d pixels wide, drawn in %v", name, width, time.Since(began).Round(time.Millisecond))
		file := filepath.Join(s.o.Dir, name+".mp4")
		height := width * 9 / 16
		for at, list := range spots {
			pix, err := exec.CommandContext(t.Context(), ffmpeg, "-nostdin", "-loglevel", "error", "-ss", at, "-i", file, "-frames:v", "1", "-f", "rawvideo", "-pix_fmt", "rgb24", "-").Output()
			if err != nil || len(pix) != 3*width*height {
				t.Fatalf("%s: picture at %s has %d bytes: %v", name, at, len(pix), err)
			}
			for _, p := range list {
				if got := pix[3*(p.y*height/1080*width+p.x*width/1920):][:3]; !colorNear(got, p.want) {
					t.Errorf("%s: at %s s, %v at %d,%d, want %v", name, at, got, p.x, p.y, p.want)
				}
			}
		}
		return file
	}
	spots := map[string][]spot{
		"0.5": {{500, 300, yellow}, {600, 675, black}, {425, 675, white}},
		"2":   {{500, 300, yellow}, {600, 675, red}, {425, 675, white}, {900, 675, black}},
		// The video is over after two seconds, and its last picture stays.
		"3.8": {{500, 300, yellow}, {750, 675, red}},
	}
	file := air("layer", videoLayerJob(digest), 1280, spots)
	pcm, err := exec.CommandContext(t.Context(), ffmpeg, "-nostdin", "-loglevel", "error", "-i", file, "-f", "s16le", "-ac", "1", "-ar", "8000", "-").Output()
	if err != nil {
		t.Fatal(err)
	}
	peak := func(from, to int) (top int) { // in tenths of a second
		for i := 1600 * from; i+1 < min(len(pcm), 1600*to); i += 2 {
			top = max(top, int(int16(binary.LittleEndian.Uint16(pcm[i:]))))
		}
		return top
	}
	if before, during := peak(0, 9), peak(12, 27); before > 100 || during < 1000 {
		t.Errorf("sound before the video %d, with it %d", before, during)
	}

	over := videoLayerJob(digest)
	over.Scene.Video = &SceneVideo{AssetDigest: digest, Mode: "background", Fit: "cover"}
	air("over-background", over, 1280, map[string][]spot{"2": {{600, 675, red}, {500, 300, yellow}, {1800, 300, blue}}})
	over.Scene.Video.KeyGreen, over.Scene.Video.KeyColor = true, "#0047bb"
	air("over-keyed-background", over, 1280, map[string][]spot{"2": {{600, 675, red}, {500, 300, yellow}, {1800, 300, black}}})

	plain := videoLayerJob(digest)
	plain.Doc.Layers[1].Video = nil
	air("plain", plain, 1280, map[string][]spot{"2": {{500, 300, blue}, {350, 675, red}, {700, 675, blue}, {425, 675, white}, {1500, 300, black}}})

	after := videoLayerJob(digest)
	after.Doc.Layers[1].Video = &scene.VideoFile{Offset: 20}
	air("after-the-end", after, 1280, map[string][]spot{"2": {{500, 300, yellow}}})

	defer func(d time.Duration) { videoScenePatience = d }(videoScenePatience)
	videoScenePatience = time.Nanosecond
	air("slow", videoLayerJob(digest), 640, spots)

	missing := videoLayerJob(strings.Repeat("0", 64))
	missing.Hash = "missing"
	if s.execute(t.Context(), missing) == nil {
		t.Error("a missing video gives a scene without it")
	}
}

// Until the file is ready a still airs, and it has the video too.
func TestStremioStillHasTheVideoLayer(t *testing.T) {
	ffmpeg, err := exec.LookPath("ffmpeg")
	if err != nil {
		t.Skip("ffmpeg is not installed")
	}
	s := testService(t, Options{FFmpeg: func() string { return ffmpeg }})
	job := videoLayerJob(cardVideo(t, s, ffmpeg))
	job.Bind.Assets = map[string]image.Image{}
	s.stillMovies(t.Context(), &job, 2, 1280)
	picture := raster.Render(job.Doc, job.Bind, 2, 1280, 720)
	for _, c := range []struct {
		x, y int
		want [3]int
	}{{500, 300, [3]int{255, 255, 0}}, {600, 675, [3]int{255, 0, 0}}, {425, 675, [3]int{255, 255, 255}}} {
		if got := picture.Pix[picture.PixOffset(c.x*2/3, c.y*2/3):][:3]; !colorNear(got, c.want) {
			t.Errorf("%v at %d,%d, want %v", got, c.x, c.y, c.want)
		}
	}
}

// What the programme puts behind a video is part of the file, so another
// programme needs another file. What is in front is still drawn on air.
func TestStremioVideoLayerKeepsTheProgrammeBehind(t *testing.T) {
	s := testService(t, Options{})
	look := cloneSeededLook(t, s, "layered", "Layered")
	look.Scenes = []StyleScene{{
		ID: "next", Name: "Next", Role: "upnext", Enabled: true, Weight: 1,
		Document: scene.Document{V: 1, Moment: "upnext", Duration: 8, Poster: 4, Layers: []scene.Layer{
			{ID: "now", Type: "text", Text: "{now.title}", X: 100.0, Y: 100.0, Size: 40.0, Font: "inter", Fill: "#ffffff"},
			{ID: "poster", Type: "art", Src: "{later.poster}", X: 300.0, Y: 200.0, W: 300.0, H: 450.0},
			{ID: "film", Type: "video", Src: strings.Repeat("a", 64), X: 200.0, Y: 200.0, W: 640.0, H: 360.0},
			{ID: "box", Type: "rect", X: 0.0, Y: 900.0, W: 400.0, H: 100.0, Fill: "#ffffff", Blend: "screen"},
			{ID: "title", Type: "text", Text: "{next.title}", X: 100.0, Y: 300.0, Size: 40.0, Font: "inter", Fill: "#ffffff"},
		}},
	}}
	s.mu.Lock()
	s.looks[look.ID] = look
	s.mu.Unlock()
	request := func(now, next, poster string) core.ClipRequest {
		return core.ClipRequest{
			LookID: look.ID, Moment: "upnext",
			Bind: map[string]string{"now.title": now, "next.title": next},
			Art:  map[string]string{"later.poster": poster, "next.poster": "other"},
		}
	}
	plan := func(now, next, poster string) renderJob {
		t.Helper()
		job, ok := s.plan(request(now, next, poster))
		if !ok {
			t.Fatal("the scene has no file, so its video does not air")
		}
		return job
	}
	first := plan("A", "B", "one")
	if len(first.Doc.Layers) != 4 || first.Bind.Slots["now.title"] != "A" || len(first.Request.Art) != 1 || first.Request.Art["later.poster"] != "one" {
		t.Errorf("the file has %d layers, %v and %v", len(first.Doc.Layers), first.Bind.Slots, first.Request.Art)
	}
	if plan("A", "C", "one").Hash != first.Hash {
		t.Error("what is in front of the video needs a new file")
	}
	if plan("D", "B", "one").Hash == first.Hash || plan("A", "B", "two").Hash == first.Hash {
		t.Error("another programme would air behind the video")
	}
	raw, _ := s.planRaw(request("A", "B", "one"))
	if _, live, ok := raw.split(); !ok || len(live.Layers) != 1 || live.Layers[0].ID != "title" {
		t.Errorf("drawn on air: %+v (%v)", live.Layers, ok)
	}
	if first.renderBudget() != videoSceneBudget {
		t.Error("no extra time to draw the video")
	}
}

// A style keeps its video layers when it is saved, and takes none that cannot air.
func TestStremioVideoLayerIsSaved(t *testing.T) {
	ctx := context.Background()
	s := testService(t, Options{})
	a, err := s.putAsset(ctx, "film", "video", "", "video/mp4", []byte("a video"))
	if err != nil {
		t.Fatal(err)
	}
	look, err := s.Look(ctx, "nocturne")
	if err != nil {
		t.Fatal(err)
	}
	look.ID, look.Name, look.ChannelIDs = "", "With a video", nil
	at := func(role string) *StyleScene {
		for i := range look.Scenes {
			if look.Scenes[i].Role == role {
				return &look.Scenes[i]
			}
		}
		t.Fatalf("no %s scene", role)
		return nil
	}
	film := scene.Layer{
		ID: "film", Name: "Film", Type: "video", Src: a.Digest, X: 10.0, Y: 20.0, W: 640.0, H: 360.0, Start: 1, End: 3, Fit: "contain",
		Video: &scene.VideoFile{Offset: 2.5, Sound: true, KeyGreen: true, KeyColor: "#0047bb", KeyStrength: 70},
	}
	upnext := at("upnext")
	upnext.Document.Layers = append([]scene.Layer{film}, upnext.Document.Layers...)
	repaired, err := RepairLook(look)
	if err != nil {
		t.Fatal(err)
	}
	look = repaired
	saved, err := s.SaveLook(ctx, look)
	if err != nil {
		t.Fatal(err)
	}
	stored, err := s.Look(ctx, saved.ID)
	if err != nil {
		t.Fatal(err)
	}
	look = stored
	got := at("upnext").Document.Layers[0]
	if got.Type != "video" || got.Src != a.Digest || got.Start != 1 || got.End != 3 || got.Fit != "contain" || got.Video == nil || *got.Video != *film.Video {
		t.Errorf("saved as %+v with %+v", got, got.Video)
	}
	if kind := lookAssetDigests(stored)[a.Digest]; kind != "video" {
		t.Errorf("the library does not know that the video is used: %q", kind)
	}

	fails := func(what string, change func()) {
		t.Helper()
		look, err = s.Look(ctx, saved.ID)
		if err != nil {
			t.Fatal(err)
		}
		change()
		if _, err := s.SaveLook(ctx, look); err == nil {
			t.Errorf("%s is saved", what)
		}
	}
	fails("a video that is not in the library", func() { at("upnext").Document.Layers[0].Src = strings.Repeat("0", 64) })
	fails("a video layer without a video", func() { at("upnext").Document.Layers[0].Src = nil })
	fails("a video layer in the lower third", func() {
		third := at("lowerthird")
		third.Document.Layers = append(third.Document.Layers, film)
	})
}
