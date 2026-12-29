package raster

import (
	"image"
	"slices"

	"github.com/braedonsaunders/ether/internal/onair/scene"
)

// Same reports whether the pictures at a and b are equal.
func (s *Sequence) Same(a, b float64) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	return a == b || !s.procedural && s.frameKey(a) == s.frameKey(b)
}

// FrameOver draws the scene at t over the picture in dst, so that its layers
// mix with that picture. It leaves the scene's finishing effects out.
func (s *Sequence) FrameOver(t float64, dst *image.RGBA) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.over(t, dst)
}

func (s *Sequence) over(t float64, dst *image.RGBA) {
	r := &s.renderer
	r.t = t
	r.layers(&surface{dst, dst.Rect}, s.doc.Layers, matrix{a: float64(s.w) / 1920, d: float64(s.h) / 1080}, 1, nil)
	s.RasterCalls++
}

// FrameOverLevels draws the scene at t over three opaque pictures: one that
// began black, one in middle gray and one white. Together they tell what each
// pixel does to any colour behind it. The finishing effects change only what
// the scene draws, as they do in Frame.
func (s *Sequence) FrameOverLevels(t float64, black, gray, white *image.RGBA) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if len(s.doc.Post) == 0 {
		s.over(t, black)
		s.over(t, gray)
		s.over(t, white)
		return
	}
	blackBelow, whiteBelow := slices.Clone(black.Pix), slices.Clone(white.Pix)
	s.over(t, black)
	s.over(t, gray)
	s.over(t, white)
	plain := slices.Clone(black.Pix)
	s.renderer.post(black, s.doc.Post)
	for i := 0; i < len(plain); i += 4 {
		if [3]byte(plain[i:i+3]) == [3]byte(blackBelow[i:i+3]) && [3]byte(white.Pix[i:i+3]) == [3]byte(whiteBelow[i:i+3]) {
			copy(black.Pix[i:i+3], plain[i:i+3])
			continue
		}
		for c := i; c < i+3; c++ {
			before := int(plain[c])
			own := 255 - max(0, int(white.Pix[c])-before)
			after := min(int(black.Pix[c]), max(own, before))
			black.Pix[c] = byte(after)
			gray.Pix[c] = byte(max(0, min(255, int(gray.Pix[c])+after-before)))
			white.Pix[c] = byte(max(0, min(255, int(white.Pix[c])+after-before)))
		}
	}
}

// blendsInside reports whether a group has layers that mix with what is behind
// it. Such a group fades layer by layer, so that they keep mixing.
func blendsInside(l scene.Layer) bool { return scene.Blends(l.Layers) }
