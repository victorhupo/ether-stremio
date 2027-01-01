package onair

import (
	"encoding/binary"
	"os"
	"os/exec"
	"path/filepath"
	"testing"

	"github.com/braedonsaunders/ether/internal/onair/raster"
	"github.com/braedonsaunders/ether/internal/onair/scene"
)

// The video behind a scene is heard only when the scene asks for it, and one
// without sound still airs.
func TestStremioBackgroundVideoSound(t *testing.T) {
	ffmpeg, err := exec.LookPath("ffmpeg")
	if err != nil {
		t.Skip("ffmpeg is not installed")
	}
	s := testService(t, Options{FFmpeg: func() string { return ffmpeg }})
	dir := t.TempDir()
	upload := func(name string, sound ...string) string {
		t.Helper()
		path := filepath.Join(dir, name+".mp4")
		args := append([]string{"-nostdin", "-loglevel", "error", "-f", "lavfi", "-i", "color=c=blue:s=320x180:r=30:d=3"}, sound...)
		if out, err := exec.CommandContext(t.Context(), ffmpeg, append(args, "-c:v", "libx264", "-pix_fmt", "yuv420p", path)...).CombinedOutput(); err != nil {
			t.Fatalf("make %s: %v: %s", name, err, out)
		}
		b, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		a, err := s.putAsset(t.Context(), name, "video", "", "video/mp4", b)
		if err != nil {
			t.Fatal(err)
		}
		return a.Digest
	}
	loud, silent := upload("loud", "-f", "lavfi", "-i", "sine=frequency=440:duration=3", "-c:a", "aac"), upload("silent")
	// peak renders the scene's file and returns its loudest sample.
	peak := func(hash string, v SceneVideo) int {
		t.Helper()
		v.Mode, v.Fit = "background", "cover"
		job := renderJob{
			Hash:  hash,
			Scene: StyleScene{ID: "s", Role: "ident", Video: &v},
			Doc:   scene.Document{V: 1, Moment: "ident", Duration: 4, Poster: 2, Layers: []scene.Layer{{ID: "box", Type: "rect", X: 0.0, Y: 0.0, W: 200.0, H: 200.0, Fill: "#ffffff"}}},
			Bind:  raster.Bindings{},
		}
		if err := s.execute(t.Context(), job); err != nil {
			t.Fatalf("%s: %v", hash, err)
		}
		pcm, err := exec.CommandContext(t.Context(), ffmpeg, "-nostdin", "-loglevel", "error", "-i", filepath.Join(s.o.Dir, hash+".mp4"), "-f", "s16le", "-ac", "1", "-").Output()
		if err != nil {
			t.Fatalf("read %s: %v", hash, err)
		}
		top := 0
		for i := 0; i+1 < len(pcm); i += 2 {
			top = max(top, int(int16(binary.LittleEndian.Uint16(pcm[i:]))))
		}
		// The file that is saved while the scene is already on air.
		opts, err := s.masterEncodeOptions(t.Context(), job)
		if err != nil || (len(opts.Sounds) > 0) != (top > 100) {
			t.Errorf("%s: saved on air with %d sounds (%v), loudest sample %d", hash, len(opts.Sounds), err, top)
		}
		return top
	}
	if top := peak("off", SceneVideo{AssetDigest: loud}); top > 100 {
		t.Errorf("heard without asking: %d", top)
	}
	if top := peak("on", SceneVideo{AssetDigest: loud, Sound: true}); top < 1000 {
		t.Errorf("not heard: %d", top)
	}
	if top := peak("keyed", SceneVideo{AssetDigest: loud, Sound: true, KeyGreen: true}); top < 1000 {
		t.Errorf("not heard with a transparent colour: %d", top)
	}
	if top := peak("silent", SceneVideo{AssetDigest: silent, Sound: true}); top > 100 {
		t.Errorf("a silent video makes sound: %d", top)
	}
	standby := StyleScene{Role: "standby", Video: &SceneVideo{AssetDigest: loud, Sound: true}}
	if got := s.backgroundSound(t.Context(), standby, filepath.Join(dir, "loud.mp4")); got != nil {
		t.Error("the holding picture makes sound")
	}
}
