package onair

import (
	"bytes"
	"context"
	"fmt"
	"image"
	"image/draw"
	"io"
	"strconv"
	"time"

	"github.com/braedonsaunders/ether/internal/mediaproc"
)

const videoFramesTimeout = 90 * time.Second

// VideoFrames reads a scene's video at a given size and rate. After its end it
// keeps the last picture.
type VideoFrames struct {
	cmd           *mediaproc.Cmd
	out           io.ReadCloser
	problems      *bytes.Buffer
	key           *ColorKey
	frame, spare  []byte
	started, done bool
}

func (v OverlayVideo) frameArgs(width, height, num, den int, span time.Duration) []string {
	args := []string{"-nostdin", "-hide_banner", "-loglevel", "error", "-threads", "2"}
	args = append(args, clearVideoDecoder(v.Path)...)
	if v.Start > 0 {
		args = append(args, "-ss", strconv.FormatFloat(v.Start, 'f', 6, 64))
	}
	fit := fmt.Sprintf("scale=%d:%d:force_original_aspect_ratio=increase,crop=%d:%d,format=rgba", width, height, width, height)
	if v.Fit == "contain" {
		fit = fmt.Sprintf("scale=%d:%d:force_original_aspect_ratio=decrease,format=rgba,pad=%d:%d:(ow-iw)/2:(oh-ih)/2:color=black@0", width, height, width, height)
	}
	return append(args, "-i", v.Path, "-map", "0:v:0", "-an", "-sn", "-dn",
		"-t", strconv.FormatFloat(span.Seconds(), 'f', 3, 64),
		"-vf", fmt.Sprintf("setpts=PTS-STARTPTS,fps=%d/%d,%s", num, den, fit),
		"-f", "rawvideo", "-pix_fmt", "rgba", "pipe:1")
}

// Frames starts reading the video with num/den pictures a second.
func (v OverlayVideo) Frames(ctx context.Context, width, height, num, den int, span time.Duration) (*VideoFrames, error) {
	cmd := mediaproc.CommandContext(ctx, videoFramesTimeout, v.FFmpeg, v.frameArgs(width, height, num, den, span)...)
	out, err := cmd.StdoutPipe()
	if err != nil {
		return nil, err
	}
	f := &VideoFrames{cmd: cmd, out: out, problems: &bytes.Buffer{}, key: v.Key, frame: make([]byte, 4*width*height), spare: make([]byte, 4*width*height)}
	cmd.Stderr = f.problems
	if err := cmd.Start(); err != nil {
		_ = out.Close()
		return nil, err
	}
	return f, nil
}

func (f *VideoFrames) Close() {
	f.cmd.Abort()
	_ = f.out.Close()
}

// Next moves on by one picture and reports whether it differs from the last.
func (f *VideoFrames) Next() (bool, error) {
	if f.done {
		return false, nil
	}
	if _, err := io.ReadFull(f.out, f.spare); err != nil {
		f.done = true
		if !f.started {
			_ = f.cmd.Wait()
			return false, fmt.Errorf("read scene video: %w: %s", err, bytes.TrimSpace(f.problems.Bytes()))
		}
		return false, nil
	}
	fresh := !f.started || !bytes.Equal(f.frame, f.spare)
	f.frame, f.spare, f.started = f.spare, f.frame, true
	return fresh, nil
}

// Draw replaces the whole canvas with the current picture.
func (f *VideoFrames) Draw(canvas *image.RGBA) {
	if f.key != nil {
		f.key.Apply(canvas.Pix, f.frame)
		return
	}
	draw.Draw(canvas, canvas.Rect, &image.NRGBA{Pix: f.frame, Stride: canvas.Stride, Rect: canvas.Rect}, image.Point{}, draw.Src)
}
