package onair

import (
	"bytes"
	"context"
	"io"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/braedonsaunders/ether/internal/core"
	"github.com/braedonsaunders/ether/internal/onair/scene"
)

// A scene's file lasts its whole seconds, also when they aren't a multiple of
// four, up to the longest scene there is.
func TestStremioSceneFileLastsItsSeconds(t *testing.T) {
	ffmpeg, err := exec.LookPath("ffmpeg")
	if err != nil {
		t.Skip("ffmpeg is not installed")
	}
	ffprobe, err := exec.LookPath("ffprobe")
	if err != nil {
		t.Skip("ffprobe is not installed")
	}
	s := testService(t, Options{FFmpeg: func() string { return ffmpeg }})
	digest := cardVideo(t, s, ffmpeg)
	plain := func(seconds float64) renderJob {
		job := videoLayerJob(digest)
		job.Doc.Duration = seconds
		job.Doc.Layers = []scene.Layer{{ID: "card", Type: "rect", X: 400.0, Y: 600.0, W: 50.0, H: 150.0, Fill: "#ffffff"}}
		return job
	}
	film := videoLayerJob(digest)
	film.Doc.Duration = 10
	over := plain(7)
	over.Scene.Video = &SceneVideo{AssetDigest: digest, Mode: "background", Fit: "cover", KeyGreen: true, KeyColor: "#0047bb", KeyStrength: 60}
	for name, job := range map[string]renderJob{"plain": plain(30), "odd": plain(5), "film": film, "over": over} {
		job.Hash = name
		if err := s.execute(t.Context(), job); err != nil {
			t.Errorf("%s: %v", name, err)
			continue
		}
		out, err := exec.CommandContext(t.Context(), ffprobe, "-v", "error", "-select_streams", "v:0", "-count_packets",
			"-show_entries", "stream=nb_read_packets", "-of", "csv=p=0", filepath.Join(s.o.Dir, name+".mp4")).Output()
		if got, want := strings.Trim(strings.TrimSpace(string(out)), ","), strconv.Itoa(int(job.Doc.Duration)*30); err != nil || got != want {
			t.Errorf("%s: %s pictures, want %s: %v", name, got, want, err)
		}
	}
}

// fileFrames reads a scene's file as the channel does, in 64 by 36 points.
type fileFrames struct {
	cmd *exec.Cmd
	out io.ReadCloser
}

func (f *fileFrames) ReadFrame(video []byte) ([]byte, error) {
	_, err := io.ReadFull(f.out, video)
	return nil, err
}

func (f *fileFrames) Close() error {
	_ = f.out.Close()
	_ = f.cmd.Process.Kill()
	_ = f.cmd.Wait()
	return nil
}

// A ten-second scene with a video is ready before its time, and moves on air.
func TestStremioSceneWithItsOwnLengthMoves(t *testing.T) {
	ffmpeg, err := exec.LookPath("ffmpeg")
	if err != nil {
		t.Skip("ffmpeg is not installed")
	}
	s := testService(t, Options{FFmpeg: func() string { return ffmpeg }})
	digest := cardVideo(t, s, ffmpeg)
	look := cloneSeededLook(t, s, "own-length", "Own length")
	for i := range look.Scenes {
		if look.Scenes[i].Role == "upnext" {
			doc := &look.Scenes[i].Document
			doc.Duration, doc.Poster = 10, 2
			doc.Layers = videoLayerJob(digest).Doc.Layers
		}
	}
	role := look.Roles["upnext"]
	role.Duration = 10
	look.Roles["upnext"] = role
	if look, err = s.SaveLook(t.Context(), look); err != nil {
		t.Fatal(err)
	}
	r := core.ClipRequest{LookID: look.ID, Moment: "upnext", ChannelID: "c", Bind: map[string]string{"channel.name": "Canal", "next.title": "Grachi"}, Art: map[string]string{}, Boundary: time.Now().Add(2 * time.Minute)}
	s.Ensure(t.Context(), r)
	for began := time.Now(); ; time.Sleep(100 * time.Millisecond) {
		if _, ready := s.Clip(t.Context(), r); ready {
			break
		}
		if time.Since(began) > 90*time.Second {
			t.Fatal("the scene's file is not ready")
		}
	}
	m, mode, err := s.OpenMoment(t.Context(), r, 64, 36, 30, 1, false, func(ctx context.Context, path string, _ bool) (FrameReader, error) {
		cmd := exec.CommandContext(ctx, ffmpeg, "-nostdin", "-loglevel", "error", "-i", path, "-vf", "scale=64:36", "-f", "rawvideo", "-pix_fmt", "yuv420p", "-")
		out, err := cmd.StdoutPipe()
		if err != nil {
			return nil, err
		}
		return &fileFrames{cmd, out}, cmd.Start()
	})
	if err != nil {
		t.Fatal(err)
	}
	defer m.Close()
	if mode == "static-plate" {
		t.Error("the scene airs as a still")
	}
	picture, first := make([]byte, 64*36*3/2), []byte(nil)
	count, moved := 0, false
	for ; ; count++ {
		if _, err := m.ReadFrame(picture); err != nil {
			break
		}
		if count == 36 { // the video has begun
			first = bytes.Clone(picture)
		}
		moved = moved || count > 36 && count < 90 && !bytes.Equal(first, picture)
	}
	if count != 300 || !moved {
		t.Errorf("%d pictures on air, moving: %v", count, moved)
	}
}
