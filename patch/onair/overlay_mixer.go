package onair

import (
	"image"
	"time"

	"github.com/braedonsaunders/ether/internal/onair/raster"
	"github.com/braedonsaunders/ether/internal/onair/scene"
)

const overlayWindow = 15 // pictures between two looks at the time they take

// overlayMixer draws a scene's live layers so that they mix with the picture
// behind them, and gives up on what is too slow for the channel.
type overlayMixer struct {
	frame, before *image.RGBA
	plain         bool // do not mix
	held          bool // do not move
	pictures      int
	spent         time.Duration
}

// overVideo reports whether the scene is drawn over its own video.
func (j renderJob) overVideo() bool {
	v := j.Scene.Video
	return v != nil && v.Mode == "background" && j.Request.AssetDigest == "" && j.Doc.Moment != "standby"
}

// needsSplit reports whether part of the scene is drawn while it is on air.
func (j renderJob) needsSplit() bool {
	return scene.HasLiveSlots(j.Doc) || j.overVideo() && scene.Blends(j.Doc.Layers)
}

func (j renderJob) split() (base scene.Document, overlay scene.Document, ok bool) {
	behind := scene.ThroughVideos(j.Doc)
	if behind > 0 {
		defer func() { scene.RewriteLineupHeading(&base, j.Request.Bind["lineup.heading"]) }()
	}
	if j.keyed() {
		behind = max(behind, scene.BehindVideo(j.Doc))
	}
	switch {
	case j.overVideo():
		return scene.SplitOverVideo(j.Doc, behind)
	case behind > 0:
		return scene.SplitAt(j.Doc, behind)
	}
	return scene.SplitSlotLayers(j.Doc)
}

// drawOverlay draws the live layers at t over video.
func (m *MomentStream) drawOverlay(t float64, video []byte) {
	began := time.Now()
	mixes := !m.mixer.plain && scene.Blends(m.overlayDoc.Layers)
	if m.mixer.held {
		t = max(1, m.overlayDoc.Poster)
	}
	if mixes {
		m.mixer.draw(m.overlaySequence, t, video, m.width, m.height)
	} else {
		blendPremulRGBAOverI420(m.overlaySequence.Frame(t), video, m.width, m.height)
	}
	m.mixer.spent += time.Since(began)
	if m.mixer.pictures++; m.mixer.pictures < overlayWindow {
		return
	}
	limit := time.Second * overlayWindow * 3 / 4 * time.Duration(m.fpsDen) / time.Duration(m.fpsNum)
	if m.mixer.spent > limit && !m.mixer.held {
		if mixes {
			m.mixer.plain = true
		} else if m.mixer.plain || scene.Procedural(m.overlayDoc.Layers) {
			m.mixer.held = true
		}
		if m.service != nil {
			m.service.o.Logger.Warn("scene's live layers are slow; simplifying them", "moment", m.moment, "mixing", mixes, "per_picture", m.mixer.spent/overlayWindow)
		}
	}
	m.mixer.pictures, m.mixer.spent = 0, 0
}

// draw mixes the layers with the I420 picture in video, in the numbers of
// rgbaToI420. Only the 2x2 blocks that change are written.
func (m *overlayMixer) draw(layers *raster.Sequence, t float64, video []byte, w, h int) {
	if m.frame == nil {
		m.frame, m.before = image.NewRGBA(image.Rect(0, 0, w, h)), image.NewRGBA(image.Rect(0, 0, w, h))
	}
	pix, stride, plane := m.frame.Pix, m.frame.Stride, w*h
	for y := range h {
		row := pix[y*stride:][:4*w]
		for x := range w {
			light := 298*(int(video[y*w+x])-16) + 128
			chroma := plane + y/2*(w/2) + x/2
			u, v := int(video[chroma])-128, int(video[chroma+plane/4])-128
			row[4*x] = byte(max(0, min(255, (light+459*v)>>8)))
			row[4*x+1] = byte(max(0, min(255, (light-55*u-136*v)>>8)))
			row[4*x+2] = byte(max(0, min(255, (light+541*u)>>8)))
			row[4*x+3] = 255
		}
	}
	copy(m.before.Pix, pix)
	layers.FrameOver(t, m.frame)
	old := m.before.Pix
	for y := 0; y+1 < h; y += 2 {
		for x := 0; x+1 < w; x += 2 {
			i := y*stride + 4*x
			if [8]byte(pix[i:i+8]) == [8]byte(old[i:i+8]) && [8]byte(pix[i+stride:i+stride+8]) == [8]byte(old[i+stride:i+stride+8]) {
				continue
			}
			red, green, blue := 0, 0, 0
			for p := range 4 {
				at := i + p/2*stride + 4*(p%2)
				r, g, b := int(pix[at])-int(old[at]), int(pix[at+1])-int(old[at+1]), int(pix[at+2])-int(old[at+2])
				red, green, blue = red+r, green+g, blue+b
				j := (y+p/2)*w + x + p%2
				video[j] = byte(max(0, min(255, int(video[j])+(47*r+157*g+16*b)/256)))
			}
			chroma := plane + y/2*(w/2) + x/2
			video[chroma] = byte(max(0, min(255, int(video[chroma])+(-26*red-87*green+112*blue)/1024)))
			video[chroma+plane/4] = byte(max(0, min(255, int(video[chroma+plane/4])+(112*red-102*green-10*blue)/1024)))
		}
	}
}
