package onair

import (
	"context"
	"image"
	"image/draw"
	"time"

	"github.com/braedonsaunders/ether/internal/onair/encode"
	"github.com/braedonsaunders/ether/internal/onair/raster"
	"github.com/braedonsaunders/ether/internal/onair/scene"
)

// keyed reports whether the scene is drawn over its own video and a colour of
// that video is transparent. The layers that fill the screen show through it.
func (j renderJob) keyed() bool {
	v := j.Scene.Video
	return v != nil && v.Mode == "background" && v.KeyGreen && j.Request.AssetDigest == ""
}

// liveBackground returns what the programme puts in the layers behind a video,
// such as its artwork. It cannot be drawn later, over the video, so it is part
// of the master.
func (j renderJob) liveBackground(art map[string]string) (slots, pictures map[string]string) {
	if !j.keyed() && !j.hasVideoLayers() {
		return nil, nil
	}
	for _, slot := range scene.LiveSlots(j.Doc.Layers) {
		if v, ok := j.Bind.Slots[slot]; ok {
			if slots == nil {
				slots = map[string]string{}
			}
			slots[slot] = v
		}
		if v, ok := art[slot]; ok {
			if pictures == nil {
				pictures = map[string]string{}
			}
			pictures[slot] = v
		}
	}
	return slots, pictures
}

// keyedFrames draws a keyed scene whole. The pictures have to be asked for in
// order; asking for the first again starts over. Call stop at the end.
func keyedFrames(ctx context.Context, ffmpeg string, j renderJob, file encode.VideoInput, width, height int) (frames func(int) *image.RGBA, stop func()) {
	behind, front := scene.SplitBehind(j.Doc, scene.BehindVideo(j.Doc))
	below, above := raster.NewSequence(behind, j.Bind, width, height), raster.NewSequence(front, j.Bind, width, height)
	source := OverlayVideo{FFmpeg: ffmpeg, Path: file.Path, Fit: file.Fit, Start: file.Start, Key: j.Scene.Video.key()}
	picture := image.NewRGBA(image.Rect(0, 0, width, height))
	var video *VideoFrames
	var last, lastBelow, lastAbove *image.RGBA
	stop = func() {
		if video != nil {
			video.Close()
			video = nil
		}
	}
	return func(i int) *image.RGBA {
		t := float64(i) / 30
		if j.Doc.Moment == "standby" {
			t = max(1, j.Doc.Poster)
		} else if assetLoop(j.Doc.Moment) {
			t = min(t, j.Doc.Duration-t)
		}
		if i == 0 {
			stop()
			var err error
			if video, err = source.Frames(ctx, width, height, 30, 1, time.Duration(j.Doc.Duration*float64(time.Second))); err != nil {
				panic(err) // the encoder reports it as this picture's error
			}
			last = nil
		}
		fresh, err := video.Next()
		if err != nil {
			panic(err)
		}
		back, top := below.Frame(t), above.Frame(t)
		if last != nil && !fresh && back == lastBelow && top == lastAbove {
			return last
		}
		if fresh {
			video.Draw(picture)
		}
		out := image.NewRGBA(picture.Rect)
		copy(out.Pix, back.Pix)
		draw.Draw(out, out.Rect, picture, image.Point{}, draw.Over)
		draw.Draw(out, out.Rect, top, top.Rect.Min, draw.Over)
		last, lastBelow, lastAbove = out, back, top
		return out
	}, stop
}
