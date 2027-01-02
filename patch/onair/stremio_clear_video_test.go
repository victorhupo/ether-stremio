package onair

import (
	"bytes"
	"context"
	"encoding/json"
	"image"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
	"time"

	"github.com/braedonsaunders/ether/internal/core"
	"github.com/braedonsaunders/ether/internal/onair/raster"
	"github.com/braedonsaunders/ether/internal/onair/scene"
)

// A WebM video with transparency shows what is behind it: the layers below, in
// a full-screen scene, and the programme, in the lower third. A part of it cut
// in the Library is transparent too.
func TestStremioTransparentVideo(t *testing.T) {
	ffmpeg, err := exec.LookPath("ffmpeg")
	if err != nil {
		t.Skip("ffmpeg is not installed")
	}
	s := testService(t, Options{FFmpeg: func() string { return ffmpeg }, Probe: func(context.Context, string) (*core.MediaInfo, error) {
		return &core.MediaInfo{Duration: 2 * time.Second, Streams: []core.StreamInfo{{Type: "video"}}}, nil
	}})
	// Red, of which only the left half can be seen.
	film := func(codec string) []byte {
		t.Helper()
		path := filepath.Join(t.TempDir(), "half.webm")
		if out, err := exec.CommandContext(t.Context(), ffmpeg, "-nostdin", "-loglevel", "error",
			"-f", "lavfi", "-i", "color=c=red:s=640x360:r=30:d=2",
			"-vf", "format=yuva420p,geq=lum='p(X,Y)':cb='cb(X,Y)':cr='cr(X,Y)':a='if(lt(X,320),255,0)'",
			"-c:v", codec, "-pix_fmt", "yuva420p", "-auto-alt-ref", "0", "-deadline", "realtime", "-cpu-used", "8", "-b:v", "1M", path).CombinedOutput(); err != nil {
			t.Fatalf("make the video: %v: %s", err, out)
		}
		b, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		return b
	}
	halves := func(name, path string) {
		t.Helper()
		video := OverlayVideo{FFmpeg: ffmpeg, Path: path, Fit: "cover", Start: .5}
		frames, err := video.Frames(t.Context(), 64, 36, 30, 1, time.Second)
		if err != nil {
			t.Fatal(err)
		}
		defer frames.Close()
		if _, err = frames.Next(); err != nil {
			t.Fatalf("%s: %v", name, err)
		}
		canvas := image.NewRGBA(image.Rect(0, 0, 64, 36))
		frames.Draw(canvas)
		if left, right := canvas.RGBAAt(16, 18), canvas.RGBAAt(48, 18); left.R < 200 || left.A < 240 || right.A > 15 {
			t.Errorf("%s: %v on the left, %v on the right", name, left, right)
		}
	}
	var digest string
	for _, codec := range []string{"libvpx", "libvpx-vp9"} {
		a, err := s.UploadAsset(t.Context(), codec, "video", "", bytes.NewReader(film(codec)))
		if err != nil {
			t.Fatal(err)
		}
		path, err := s.assetPath(t.Context(), a.Digest)
		if err != nil {
			t.Fatal(err)
		}
		halves(codec, path)
		digest = a.Digest
	}

	job := renderJob{
		Hash: "clear", Scene: StyleScene{ID: "s", Role: "ident"}, Bind: raster.Bindings{},
		Doc: scene.Document{V: 1, Moment: "ident", Duration: 4, Poster: 1, Layers: []scene.Layer{
			{ID: "behind", Type: "rect", X: 0.0, Y: 0.0, W: 1920.0, H: 1080.0, Fill: "#ffff00"},
			{ID: "film", Type: "video", Src: digest, X: 0.0, Y: 0.0, W: 1920.0, H: 1080.0},
		}},
	}
	if err := s.execute(t.Context(), job); err != nil {
		t.Fatal(err)
	}
	pix, err := exec.CommandContext(t.Context(), ffmpeg, "-nostdin", "-loglevel", "error", "-ss", "1", "-i", filepath.Join(s.o.Dir, "clear.mp4"),
		"-frames:v", "1", "-vf", "scale=64:36", "-f", "rawvideo", "-pix_fmt", "rgb24", "-").Output()
	if err != nil || len(pix) != 64*36*3 {
		t.Fatalf("%d bytes: %v", len(pix), err)
	}
	if left, right := pix[3*(18*64+16):][:3], pix[3*(18*64+48):][:3]; !colorNear(left, [3]int{255, 0, 0}) || !colorNear(right, [3]int{255, 255, 0}) {
		t.Errorf("the scene has %v on the left and %v on the right", left, right)
	}

	code, b := call(t, s.Handler(), "POST", "/assets/"+digest+"/trim", "application/json", []byte(`{"start":0.5,"end":1.5,"name":"Part"}`))
	var part Asset
	if code != http.StatusOK || json.Unmarshal(b, &part) != nil || part.Digest == "" || part.Digest == digest {
		t.Fatalf("cut: %d %s", code, b)
	}
	path, err := s.assetPath(t.Context(), part.Digest)
	if err != nil {
		t.Fatal(err)
	}
	halves("cut", path)

	opaque, err := s.assetPath(t.Context(), cardVideo(t, s, ffmpeg))
	if err != nil {
		t.Fatal(err)
	}
	if args := clearVideoDecoder(opaque); args != nil {
		t.Errorf("an MP4 is read with %v", args)
	}
	for head, want := range map[string]bool{
		"\x53\xc0\x81\x01": true, "x\x53\xc0\x53\xc0\x84\x00\x00\x00\x01": true,
		"\x53\xc0\x81\x00": false, "\x53\xc0": false, "\x53\xc0\x88\x01": false, "": false,
	} {
		if hasAlphaMode([]byte(head)) != want {
			t.Errorf("%x: want %t", head, want)
		}
	}
}
