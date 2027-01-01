package onair

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/braedonsaunders/ether/internal/core"
	"github.com/braedonsaunders/ether/internal/onair/scene"
)

func clipLook(t *testing.T, s *Service, layers ...scene.Layer) string {
	t.Helper()
	look := cloneSeededLook(t, s, "clips", "Clips")
	look.Scenes = []StyleScene{{
		ID: "next", Name: "Next", Role: "upnext", Enabled: true, Weight: 1,
		Document: scene.Document{V: 1, Moment: "upnext", Duration: 8, Poster: 4, Layers: layers},
	}}
	s.mu.Lock()
	s.looks[look.ID] = look
	s.mu.Unlock()
	return look.ID
}

func clipLayer(id, src string, start, end float64, video *scene.VideoFile) scene.Layer {
	return scene.Layer{ID: id, Type: "video", Src: src, X: 480.0, Y: 270.0, W: 960.0, H: 540.0, Start: start, End: end, Fit: "cover", Video: video}
}

// A layer shows the programme's clip when it is ready, and the artwork that
// was chosen for it when it isn't.
func TestStremioProgrammeClipTakesItsLayer(t *testing.T) {
	s := testService(t, Options{FFmpeg: func() string { return "ffmpeg" }})
	look := clipLook(t, s,
		clipLayer("short", "{next.clip}", 1, 5.5, nil),
		clipLayer("long", "{next.clip}", 1, 7, &scene.VideoFile{Reserve: "backdrop"}),
		scene.Layer{ID: "all", Type: "group", Layers: []scene.Layer{clipLayer("after", "{later.clip}", 0, 0, nil)}},
		clipLayer("film", strings.Repeat("a", 64), 0, 0, nil),
	)
	r := core.ClipRequest{LookID: look, Moment: "upnext", Bind: map[string]string{}, Art: map[string]string{"next.poster": "p", "next.backdrop": "b", "later.backdrop": "c"}}
	if got, want := s.ClipWishes(r), []ClipWish{{"next", 6}, {"later", 8}}; !slices.Equal(got, want) {
		t.Errorf("the scene asks for %v, want %v", got, want)
	}
	other := r
	other.Moment = "lowerthird"
	if got := s.ClipWishes(other); got != nil {
		t.Errorf("the lower third asks for %v", got)
	}

	plan := func() (string, []scene.Layer) {
		t.Helper()
		job, ok := s.planRaw(r)
		if !ok || len(job.Doc.Layers) != 4 {
			t.Fatalf("no scene: %+v", job.Doc.Layers)
		}
		l := job.Doc.Layers
		return job.Hash, []scene.Layer{l[0], l[1], l[2].Layers[0], l[3]}
	}
	check := func(what string, got scene.Layer, kind, src, fit string) {
		t.Helper()
		if got.Type != kind || got.Src != src || got.Fit != fit || got.W != 960.0 || got.ID == "" {
			t.Errorf("%s: %+v", what, got)
		}
	}
	without, l := plan()
	check("the poster", l[0], "image", "{next.poster}", "contain")
	check("the backdrop", l[1], "image", "{next.backdrop}", "cover")
	check("the only picture there is", l[2], "image", "{later.backdrop}", "cover")
	check("a Library video", l[3], "video", strings.Repeat("a", 64), "cover")

	r.Bind["next.clip"] = "5-6"
	if _, l = plan(); l[0].Type != "image" {
		t.Error("a clip that is gone airs")
	}
	if err := os.MkdirAll(s.clipDir(), 0750); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(s.clipDir(), "5-6.mp4"), []byte("clip"), 0600); err != nil {
		t.Fatal(err)
	}
	with, l := plan()
	check("the clip", l[0], "video", "clip:5-6", "cover")
	check("the clip again", l[1], "video", "clip:5-6", "cover")
	check("the other programme", l[2], "image", "{later.backdrop}", "cover")
	if with == without {
		t.Error("the scene with the clip has the same file as the one without")
	}
	if src := s.looks[look].Scenes[0].Document.Layers[0].Src; src != "{next.clip}" {
		t.Errorf("the style itself changed to %v", src)
	}
	for _, id := range []string{"../5-6", "5-6.mp4", "", "5"} {
		if _, err := s.clipPath(id); err == nil {
			t.Errorf("%q is a clip", id)
		}
	}
}

// A style keeps its programme clips when it is saved.
func TestStremioProgrammeClipIsSaved(t *testing.T) {
	ctx := context.Background()
	s := testService(t, Options{})
	save := func(l scene.Layer) (scene.Layer, error) {
		t.Helper()
		look, err := s.Look(ctx, "nocturne")
		if err != nil {
			t.Fatal(err)
		}
		look.ID, look.Name, look.ChannelIDs = "", "With a clip", nil
		at := slices.IndexFunc(look.Scenes, func(sc StyleScene) bool { return sc.Role == "upnext" })
		look.Scenes[at].Document.Layers = append([]scene.Layer{l}, look.Scenes[at].Document.Layers...)
		if look, err = RepairLook(look); err != nil {
			t.Fatal(err)
		}
		saved, err := s.SaveLook(ctx, look)
		if err != nil {
			return scene.Layer{}, err
		}
		return saved.Scenes[at].Document.Layers[0], nil
	}
	for _, slot := range []string{"now", "next", "later"} {
		got, err := save(clipLayer("clip", "{"+slot+".clip}", 1, 6, &scene.VideoFile{Reserve: "backdrop", Sound: true, Offset: 3}))
		if err != nil {
			t.Fatalf("%s: %v", slot, err)
		}
		if got.Type != "video" || got.Src != "{"+slot+".clip}" || got.End != 6 || got.Video == nil || *got.Video != (scene.VideoFile{Reserve: "backdrop"}) {
			t.Errorf("%s is saved as %+v with %+v", slot, got, got.Video)
		}
	}
	if got, err := save(clipLayer("clip", "{next.title}", 1, 6, nil)); err == nil && got.ID == "clip" {
		t.Errorf("a name airs as a video: %+v", got)
	}
}

// The clip is the piece of the file that the layer needs, without sound, and
// not from where the picture is dark.
func TestStremioProgrammeClipIsCut(t *testing.T) {
	ffmpeg, err := exec.LookPath("ffmpeg")
	if err != nil {
		t.Skip("ffmpeg is not installed")
	}
	s := testService(t, Options{FFmpeg: func() string { return ffmpeg }})
	film := func(name, graph string) string {
		t.Helper()
		path := filepath.Join(t.TempDir(), name+".mp4")
		if out, err := exec.CommandContext(t.Context(), ffmpeg, "-nostdin", "-loglevel", "error",
			"-f", "lavfi", "-i", graph, "-f", "lavfi", "-i", "sine=duration=100", "-shortest",
			"-c:v", "libx264", "-preset", "ultrafast", "-pix_fmt", "yuv420p", "-c:a", "aac", path).CombinedOutput(); err != nil {
			t.Fatalf("make %s: %v: %s", name, err, out)
		}
		return path
	}
	const size = "s=320x180:r=10:"
	// Dark until 34 s, blue until 60 s and then green, always with something moving.
	opens := film("opens", "color=black:"+size+"d=34[a];color=blue:"+size+"d=26[b];color=green:"+size+"d=40[c];[a][b][c]concat=n=3[v];color=white:s=20x20:r=10:d=100[w];[v][w]overlay=x='mod(n*9,300)':y=80")
	dark := film("dark", "color=black:"+size+"d=100")
	key := core.MovieKey(7)

	if id, ok := s.ProgrammeClip(key, 3, time.Time{}); ok {
		t.Fatalf("%q before it is cut", id)
	}
	if err := s.CutProgrammeClip(t.Context(), key, 3, opens, 100*time.Second); err != nil {
		t.Fatal(err)
	}
	id, ok := s.ProgrammeClip(key, 3, time.Time{})
	if !ok {
		t.Fatal("no clip")
	}
	path, err := s.clipPath(id)
	if err != nil {
		t.Fatal(err)
	}
	pix, err := exec.CommandContext(t.Context(), ffmpeg, "-nostdin", "-loglevel", "error", "-i", path, "-vf", "scale=32:18", "-f", "rawvideo", "-pix_fmt", "rgb24", "-").Output()
	if err != nil {
		t.Fatal(err)
	}
	if frames := len(pix) / (3 * 32 * 18); frames < 88 || frames > 92 {
		t.Errorf("the clip has %d pictures, want 90", frames)
	}
	if !colorNear(pix[:3], [3]int{0, 0, 255}) {
		t.Errorf("it starts with %v, want the blue part", pix[:3])
	}
	if out, _ := exec.CommandContext(t.Context(), ffmpeg, "-nostdin", "-hide_banner", "-i", path).CombinedOutput(); strings.Contains(string(out), "Audio:") {
		t.Errorf("the clip has sound: %s", out)
	}

	now := time.Now()
	for what, c := range map[string]struct {
		key     core.RatingKey
		seconds int
		at      time.Time
		ok      bool
	}{
		"a shorter layer":    {key, 2, now.Add(time.Hour), true},
		"a longer layer":     {key, 4, now.Add(time.Hour), false},
		"another programme":  {core.MovieKey(8), 3, now.Add(time.Hour), false},
		"a scene right away": {key, 3, now.Add(time.Minute), false},
	} {
		if _, ok := s.ProgrammeClip(c.key, c.seconds, c.at); ok != c.ok {
			t.Errorf("%s: %v", what, ok)
		}
	}

	if err := s.CutProgrammeClip(t.Context(), core.MovieKey(8), 2, dark, 100*time.Second); err == nil {
		t.Error("a dark clip is kept")
	}
	if err := s.CutProgrammeClip(t.Context(), core.MovieKey(8), 2, filepath.Join(t.TempDir(), "gone.mp4"), time.Minute); err == nil {
		t.Error("a file that is gone gives a clip")
	}
	old := filepath.Join(s.clipDir(), strconv.FormatUint(uint64(core.MovieKey(9)), 10)+"-5.mp4")
	if err := os.WriteFile(old, nil, 0600); err != nil {
		t.Fatal(err)
	}
	if err := os.Chtimes(old, now, now.Add(-2*clipKept)); err != nil {
		t.Fatal(err)
	}
	s.dropOldClips()
	if files, _ := os.ReadDir(s.clipDir()); len(files) != 1 || files[0].Name() != id+".mp4" {
		t.Errorf("files left: %v", files)
	}

	// The scene that airs has the clip.
	look := clipLook(t, s, clipLayer("clip", "{next.clip}", 0, 3, nil))
	job, ok := s.planRaw(core.ClipRequest{LookID: look, Moment: "upnext", Bind: map[string]string{"next.clip": id}, Art: map[string]string{}})
	if !ok {
		t.Fatal("no scene")
	}
	job.Hash = "aired"
	if err := s.execute(t.Context(), job); err != nil {
		t.Fatal(err)
	}
	pix, err = exec.CommandContext(t.Context(), ffmpeg, "-nostdin", "-loglevel", "error", "-ss", "1", "-i", filepath.Join(s.o.Dir, "aired.mp4"), "-frames:v", "1", "-vf", "scale=1280:720", "-f", "rawvideo", "-pix_fmt", "rgb24", "-").Output()
	if err != nil || len(pix) != 3*1280*720 {
		t.Fatalf("%d bytes: %v", len(pix), err)
	}
	if got := pix[3*(250*1280+640):][:3]; !colorNear(got, [3]int{0, 0, 255}) {
		t.Errorf("%v where the clip is", got)
	}
}
