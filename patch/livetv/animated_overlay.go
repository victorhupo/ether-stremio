package livetv

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"image"
	"image/draw"
	"io"
	"log/slog"
	"math"
	"slices"
	"strconv"
	"sync"
	"time"

	"github.com/braedonsaunders/ether/internal/core"
	"github.com/braedonsaunders/ether/internal/mediaproc"
	"github.com/braedonsaunders/ether/internal/onair"
	"github.com/braedonsaunders/ether/internal/onair/raster"
	"github.com/braedonsaunders/ether/internal/onair/scene"
	"github.com/braedonsaunders/ether/internal/transcode"
)

const (
	overlayStillSpan = 8 * time.Second  // how long the still lower third is shown
	overlayLead      = 45 * time.Second // pictures are made at most this long ahead
	overlayTimeout   = 90 * time.Second
	overlayBudget    = 96 << 20 // bytes of pictures for one lower third
	overlayMinFPS    = 8
	overlayKept      = 2 // lower thirds with pictures: this programme's and the next one's
)

var errOverlayTooLarge = errors.New("the lower third is too large to animate")

// overlayRenders lets one lower third be prepared at a time, so that several
// channels do not take the processor from the programmes on air.
var overlayRenders = make(chan struct{}, 1)

type overlayVideoSource interface {
	OverlayVideo(context.Context, core.ClipRequest) (onair.OverlayVideo, bool)
}

// animatedOverlay plays a lower third with its animations and video. Its
// pictures are made in the background shortly before each showing and dropped
// after it. A showing that starts without them uses the still lower third.
type animatedOverlay struct {
	life     context.Context
	logger   *slog.Logger
	doc      scene.Document
	bindings raster.Bindings
	video    *onair.OverlayVideo
	format   transcode.RawFormat
	span     time.Duration

	mu         sync.Mutex
	cancel     context.CancelFunc // set while pictures are being made
	reel       overlayReel
	still      bool // there is nothing to animate, or it did not work
	showing    bool
	animated   bool // this showing uses the pictures
	head, tail bool // the first and last pictures are visible, so they fade
}

// overlayReel holds pictures at a fixed rate. Equal neighbours are the same
// pointer; nil is an empty picture.
type overlayReel struct {
	pictures []*videoOverlay
	fps      float64
}

func (p *scheduleBroadcastPlanner) animateOverlay(ctx context.Context, source overlaySource, request core.ClipRequest, doc scene.Document, bindings raster.Bindings, programme Programme) *animatedOverlay {
	life := p.workerCtx
	if life == nil {
		life = ctx
	}
	m := &animatedOverlay{life: life, logger: p.s.o.Logger, doc: doc, bindings: bindings, format: p.format, span: time.Duration(doc.Duration * float64(time.Second))}
	if m.span <= 0 {
		m.span = overlayStillSpan
	}
	if videos, ok := source.(overlayVideoSource); ok {
		if video, found := videos.OverlayVideo(ctx, request); found {
			m.video = &video
		}
	}
	p.overlayMoves = append(p.overlayMoves, m)
	if len(p.overlayMoves) > overlayKept {
		p.overlayMoves[0].drop()
		p.overlayMoves = append([]*animatedOverlay(nil), p.overlayMoves[1:]...)
	}
	if programme.Start.After(p.s.o.Now()) {
		m.mu.Lock()
		m.prepareLocked()
		m.mu.Unlock()
	}
	return m
}

// drop releases the pictures unless they are on air.
func (m *animatedOverlay) drop() {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.showing {
		return
	}
	if m.cancel != nil {
		m.cancel()
	}
	m.reel = overlayReel{}
}

func (m *animatedOverlay) prepareLocked() {
	if m.still || m.cancel != nil || len(m.reel.pictures) > 0 {
		return
	}
	ctx, cancel := context.WithTimeout(m.life, overlayTimeout)
	m.cancel = cancel
	go func() {
		defer cancel()
		reel, err := m.make(ctx)
		m.mu.Lock()
		defer m.mu.Unlock()
		m.cancel = nil
		if errors.Is(ctx.Err(), context.Canceled) {
			return
		}
		if err != nil {
			m.logger.Warn("animated lower third unavailable; showing it still", "error", err)
		}
		if err != nil || !reel.moves() && !reel.mixes() {
			m.still = true
			return
		}
		m.reel = reel
		m.head, m.tail = reel.pictures[0].visible(), reel.pictures[len(reel.pictures)-1].visible()
	}()
}

// blend draws the lower third at age into its showing; next is the time until
// the following showing, negative when there is none. It reports false when the
// still lower third should be drawn instead.
func (m *animatedOverlay) blend(dst []byte, f transcode.RawFormat, age, next time.Duration) bool {
	if m == nil {
		return false
	}
	picture, fade, animated := m.at(age, next)
	if animated {
		picture.blend(dst, f, fade)
	}
	return animated
}

func (m *animatedOverlay) at(age, next time.Duration) (*videoOverlay, byte, bool) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if age < 0 || age >= max(m.span, overlayStillSpan) {
		m.showing, m.animated = false, false
		if next >= 0 && next <= overlayLead {
			m.prepareLocked()
		} else if age >= 0 {
			m.reel = overlayReel{}
		}
		return nil, 0, false
	}
	if !m.showing {
		m.showing, m.animated = true, len(m.reel.pictures) > 0
	}
	if !m.animated || len(m.reel.pictures) == 0 {
		return nil, 0, m.animated
	}
	if age >= m.span {
		return nil, 0, true
	}
	fade := overlayFade(age, m.span)
	if early := age < m.span/2; early && !m.head || !early && !m.tail {
		fade = 255
	}
	i := min(int(age.Seconds()*m.reel.fps), len(m.reel.pictures)-1)
	return m.reel.pictures[i], fade, true
}

func (o *videoOverlay) visible() bool {
	if o != nil {
		if o.mix != nil {
			return true
		}
		for _, a := range o.a {
			if a > 16 {
				return true
			}
		}
	}
	return false
}

func (o *videoOverlay) size() int {
	if o == nil {
		return 0
	}
	return len(o.y) + len(o.a) + len(o.u) + len(o.v) + len(o.uvA) + o.mix.size()
}

// added is the size of o without what it shares with the picture before it.
func (o *videoOverlay) added(previous *videoOverlay) int {
	if o == previous {
		return 0
	}
	if o != nil && previous != nil && o.mix == previous.mix {
		return o.size() - o.mix.size()
	}
	return o.size()
}

func (r overlayReel) moves() bool {
	for _, picture := range r.pictures {
		if picture != r.pictures[0] {
			return true
		}
	}
	return false
}

// mixes reports whether a picture mixes with the programme, which the still
// lower third cannot do.
func (r overlayReel) mixes() bool {
	return slices.ContainsFunc(r.pictures, func(o *videoOverlay) bool { return o != nil && o.mix != nil })
}

// halve keeps every second picture and returns the size of the rest.
func (r *overlayReel) halve() int {
	kept := make([]*videoOverlay, 0, len(r.pictures)/2+1)
	size := 0
	var previous *videoOverlay
	for i := 0; i < len(r.pictures); i += 2 {
		size += r.pictures[i].added(previous)
		previous = r.pictures[i]
		kept = append(kept, previous)
	}
	r.pictures = kept
	return size
}

func (m *animatedOverlay) make(ctx context.Context) (overlayReel, error) {
	select {
	case overlayRenders <- struct{}{}:
		defer func() { <-overlayRenders }()
	case <-ctx.Done():
		return overlayReel{}, ctx.Err()
	}
	mixes := scene.Blends(m.doc.Layers) && (m.video == nil || !m.video.Replace)
	reel, err := m.film(ctx, mixes)
	if mixes && (errors.Is(err, errOverlayTooLarge) || errors.Is(err, errOverlayMixTooLarge)) {
		m.logger.Warn("lower third plays without mixing with the programme", "error", err)
		return m.film(ctx, false)
	}
	return reel, err
}

// film makes the pictures. With mixes, the layers that ask for it are mixed
// with the programme and not only with each other.
func (m *animatedOverlay) film(ctx context.Context, mixes bool) (overlayReel, error) {
	num, den := m.format.FPSNum, m.format.FPSDen
	if num <= 0 || den <= 0 {
		num, den = 30, 1
	}
	if num > 31*den {
		den *= 2
	}
	fps := float64(num) / float64(den)
	var video *overlayFrames
	if m.video != nil {
		var err error
		if video, err = openOverlayFrames(ctx, *m.video, m.format, num, den, m.span); err != nil {
			return overlayReel{}, err
		}
		defer video.close()
	}
	layers := raster.NewSequence(m.doc, m.bindings, m.format.Width, m.format.Height)
	canvas := image.NewRGBA(image.Rect(0, 0, m.format.Width, m.format.Height))
	var mixer *overlayMixer
	if mixes {
		mixer = newOverlayMixer(layers, m.format)
	}
	drawnAt := 0.0
	var reel overlayReel
	var previous *videoOverlay
	var previousPlate *image.RGBA
	size, stride, moved := 0, 1, true
	for i := range int(math.Ceil(m.span.Seconds() * fps)) {
		if ctx.Err() != nil {
			return overlayReel{}, ctx.Err()
		}
		if video != nil {
			fresh, err := video.next()
			if err != nil {
				return overlayReel{}, err
			}
			moved = moved || fresh
		}
		if i%stride != 0 {
			continue
		}
		at := float64(i) / fps
		if mixer != nil {
			if moved || !layers.Same(drawnAt, at) {
				var behind *image.RGBA
				if video != nil {
					video.draw(canvas)
					behind = canvas
				}
				picture, err := mixer.picture(at, behind, m.format, previous)
				if err != nil {
					return overlayReel{}, err
				}
				size += picture.added(previous)
				previous, drawnAt, moved = picture, at, false
			}
		} else if plate := m.plate(layers, at); moved || plate != previousPlate {
			picture := plate
			if video != nil {
				video.draw(canvas)
				if plate != nil {
					draw.Draw(canvas, canvas.Rect, plate, plate.Rect.Min, draw.Over)
				}
				picture = canvas
			}
			previous = cropOverlay(picture, m.format)
			size += previous.size()
			previousPlate, moved = plate, false
		}
		reel.pictures = append(reel.pictures, previous)
		for size > overlayBudget {
			if stride *= 2; fps/float64(stride) < overlayMinFPS {
				return overlayReel{}, errOverlayTooLarge
			}
			size = reel.halve()
		}
	}
	reel.fps = fps / float64(stride)
	return reel, nil
}

// plate draws the layers, unless the video is shown without them.
func (m *animatedOverlay) plate(layers *raster.Sequence, at float64) *image.RGBA {
	if m.video != nil && m.video.Replace {
		return nil
	}
	return layers.Frame(at)
}

// cropOverlay is compactOverlay without its slow search of the whole picture.
func cropOverlay(picture *image.RGBA, f transcode.RawFormat) *videoOverlay {
	b := picture.Rect
	minX, minY, maxX, maxY := b.Max.X, b.Max.Y, b.Min.X, b.Min.Y
	for y := b.Min.Y; y < b.Max.Y; y++ {
		row := picture.Pix[picture.PixOffset(b.Min.X, y):][:4*b.Dx()]
		first := 3
		for first < len(row) && row[first] == 0 {
			first += 4
		}
		if first >= len(row) {
			continue
		}
		last := len(row) - 1
		for row[last] == 0 {
			last -= 4
		}
		minX, maxX = min(minX, b.Min.X+first/4), max(maxX, b.Min.X+last/4+1)
		minY, maxY = min(minY, y), y+1
	}
	if minX >= maxX {
		return nil
	}
	return compactOverlay(picture.SubImage(image.Rect(minX, minY, maxX, maxY)).(*image.RGBA), f)
}

// overlayFrames reads a scene's video at the size and rate of the channel.
// After its end it keeps the last picture.
type overlayFrames struct {
	cmd           *mediaproc.Cmd
	out           io.ReadCloser
	problems      *bytes.Buffer
	green         bool
	frame, spare  []byte
	started, done bool
}

func overlayFrameArgs(video onair.OverlayVideo, f transcode.RawFormat, num, den int, span time.Duration) []string {
	args := []string{"-nostdin", "-hide_banner", "-loglevel", "error", "-threads", "2"}
	if video.Start > 0 {
		args = append(args, "-ss", strconv.FormatFloat(video.Start, 'f', 6, 64))
	}
	fit := fmt.Sprintf("scale=%d:%d:force_original_aspect_ratio=increase,crop=%d:%d,format=rgba", f.Width, f.Height, f.Width, f.Height)
	if video.Fit == "contain" {
		fit = fmt.Sprintf("scale=%d:%d:force_original_aspect_ratio=decrease,format=rgba,pad=%d:%d:(ow-iw)/2:(oh-ih)/2:color=black@0", f.Width, f.Height, f.Width, f.Height)
	}
	return append(args, "-i", video.Path, "-map", "0:v:0", "-an", "-sn", "-dn",
		"-t", strconv.FormatFloat(span.Seconds(), 'f', 3, 64),
		"-vf", fmt.Sprintf("setpts=PTS-STARTPTS,fps=%d/%d,%s", num, den, fit),
		"-f", "rawvideo", "-pix_fmt", "rgba", "pipe:1")
}

func openOverlayFrames(ctx context.Context, video onair.OverlayVideo, f transcode.RawFormat, num, den int, span time.Duration) (*overlayFrames, error) {
	cmd := mediaproc.CommandContext(ctx, overlayTimeout, video.FFmpeg, overlayFrameArgs(video, f, num, den, span)...)
	out, err := cmd.StdoutPipe()
	if err != nil {
		return nil, err
	}
	v := &overlayFrames{cmd: cmd, out: out, problems: &bytes.Buffer{}, green: video.KeyGreen, frame: make([]byte, 4*f.Width*f.Height), spare: make([]byte, 4*f.Width*f.Height)}
	cmd.Stderr = v.problems
	if err := cmd.Start(); err != nil {
		_ = out.Close()
		return nil, err
	}
	return v, nil
}

func (v *overlayFrames) close() {
	v.cmd.Abort()
	_ = v.out.Close()
}

// next moves on by one picture and reports whether it differs from the last.
func (v *overlayFrames) next() (bool, error) {
	if v.done {
		return false, nil
	}
	if _, err := io.ReadFull(v.out, v.spare); err != nil {
		v.done = true
		if !v.started {
			_ = v.cmd.Wait()
			return false, fmt.Errorf("read scene video: %w: %s", err, bytes.TrimSpace(v.problems.Bytes()))
		}
		return false, nil
	}
	fresh := !v.started || !bytes.Equal(v.frame, v.spare)
	v.frame, v.spare, v.started = v.spare, v.frame, true
	return fresh, nil
}

// draw replaces the whole canvas with the current picture.
func (v *overlayFrames) draw(canvas *image.RGBA) {
	if v.green {
		keyGreen(canvas.Pix, v.frame)
		return
	}
	draw.Draw(canvas, canvas.Rect, &image.NRGBA{Pix: v.frame, Stride: canvas.Stride, Rect: canvas.Rect}, image.Point{}, draw.Src)
}
