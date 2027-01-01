package onair

import (
	"context"
	"encoding/json"
	"errors"
	"os/exec"
	"strings"
	"testing"
	"time"

	"github.com/braedonsaunders/ether/internal/core"
)

// The video that opens a block becomes a file with its whole length and its own
// sound, and can't leave the Library while a block uses it.
func TestStremioBlockOpeningVideo(t *testing.T) {
	ffmpeg, err := exec.LookPath("ffmpeg")
	if err != nil {
		t.Skip("ffmpeg is not installed")
	}
	ffprobe, err := exec.LookPath("ffprobe")
	if err != nil {
		t.Skip("ffprobe is not installed")
	}
	s := testService(t, Options{FFmpeg: func() string { return ffmpeg }, Probe: func(context.Context, string) (*core.MediaInfo, error) {
		return &core.MediaInfo{Duration: 3 * time.Second, Streams: []core.StreamInfo{{Type: "video"}, {Type: "audio"}}}, nil
	}})
	ctx := t.Context()
	digest := cardVideo(t, s, ffmpeg)
	length, err := s.VideoLength(ctx, digest)
	if err != nil || length != 3*time.Second {
		t.Fatalf("lasts %s: %v", length, err)
	}
	if _, err := s.VideoLength(ctx, strings.Repeat("0", 64)); err == nil {
		t.Error("an unknown video has a length")
	}

	r := core.ClipRequest{Moment: "opening", ChannelID: "c", AssetDigest: digest, AssetDuration: length, Bind: map[string]string{}, Art: map[string]string{}}
	s.Ensure(ctx, r)
	var clip core.ClipRef
	for began, ready := time.Now(), false; !ready; time.Sleep(100 * time.Millisecond) {
		if clip, ready = s.Clip(ctx, r); !ready && time.Since(began) > time.Minute {
			t.Fatal("the opening's file is not ready")
		}
	}
	if clip.Duration != length {
		t.Errorf("the file lasts %s", clip.Duration)
	}
	out, err := exec.CommandContext(ctx, ffprobe, "-v", "error", "-count_packets", "-select_streams", "v:0", "-show_entries", "stream=nb_read_packets", "-of", "csv=p=0", clip.Path).Output()
	if got := strings.Trim(strings.TrimSpace(string(out)), ","); err != nil || got != "90" {
		t.Errorf("%s pictures in the file: %v", got, err)
	}
	peak, err := exec.CommandContext(ctx, ffmpeg, "-nostdin", "-i", clip.Path, "-map", "0:a", "-af", "volumedetect", "-f", "null", "-").CombinedOutput()
	if err != nil || !strings.Contains(string(peak), "max_volume") || strings.Contains(string(peak), "max_volume: -91") {
		t.Errorf("the opening has no sound: %v", err)
	}

	for _, q := range []string{
		`CREATE TABLE IF NOT EXISTS livetv_channels(id TEXT PRIMARY KEY,data TEXT NOT NULL)`,
		`CREATE TABLE IF NOT EXISTS livetv_channel_assets(channel_id TEXT NOT NULL,digest TEXT NOT NULL)`,
		`INSERT INTO livetv_channels(id,data) VALUES('plain','{"name":"Plain"}'),('none','{"blocks":null}'),
			('opened','{"name":"Opened","blocks":[{"id":"a"},{"id":"b","start":480,"opening":{"digest":"` + digest + `","durationMs":3000}}]}')`,
	} {
		if _, err := s.db.ExecContext(ctx, q); err != nil {
			t.Fatal(err)
		}
	}
	if used, err := s.libraryAsset(ctx, digest); err != nil || len(used.UsedBy) != 1 || used.UsedBy[0].Name != "Opened" {
		t.Errorf("used by %+v: %v", used.UsedBy, err)
	}
	if err := s.DeleteAsset(ctx, digest); !errors.Is(err, ErrUsed) {
		t.Errorf("a video in use is deleted: %v", err)
	}

	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer tx.Rollback()
	next := strings.Repeat("ef", 32)
	if err := replaceChannelAsset(ctx, tx, openingRefs, digest, next, &assetFacts{durationMS: 7000}); err != nil {
		t.Fatal(err)
	}
	var raw string
	if err := tx.QueryRowContext(ctx, `SELECT data FROM livetv_channels WHERE id='opened'`).Scan(&raw); err != nil {
		t.Fatal(err)
	}
	var channel struct {
		Blocks []struct {
			Start   int
			Opening *struct {
				Digest     string
				DurationMs int64
			}
		}
	}
	if err := json.Unmarshal([]byte(raw), &channel); err != nil {
		t.Fatal(err)
	}
	if b := channel.Blocks; len(b) != 2 || b[0].Opening != nil || b[1].Start != 480 || b[1].Opening == nil || b[1].Opening.Digest != next || b[1].Opening.DurationMs != 7000 {
		t.Errorf("replaced in %s", raw)
	}
}
