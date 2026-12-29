package livetv

import (
	"bytes"
	"errors"
	"image"
	"image/draw"

	"github.com/braedonsaunders/ether/internal/onair/raster"
	"github.com/braedonsaunders/ether/internal/transcode"
)

const (
	mixBlock     = 4 * 3 * 3 // bytes: 4 pixels, 3 colours, 3 levels
	mixTolerance = 3         // rounding, not a visible difference
)

var errOverlayMixTooLarge = errors.New("too much of the lower third mixes with the programme")

// overlayMix holds the 2x2 blocks of a picture whose colours depend on the
// programme behind them, as with multiply, screen and overlay. For each pixel
// levels has the result over black, over middle gray and over white.
type overlayMix struct {
	at     []uint32 // y<<16 | x of a block's first pixel
	levels []byte
}

// overlayMixer draws the pictures of a lower third that mixes with the programme.
type overlayMixer struct {
	layers             *raster.Sequence
	black, gray, white *image.RGBA
	plain              *image.RGBA
}

func newOverlayMixer(layers *raster.Sequence, f transcode.RawFormat) *overlayMixer {
	r := image.Rect(0, 0, f.Width, f.Height)
	return &overlayMixer{layers: layers, black: image.NewRGBA(r), gray: image.NewRGBA(r), white: image.NewRGBA(r), plain: image.NewRGBA(r)}
}

// picture draws the scene at t with video, which may be nil, behind its layers.
// Equal parts are shared with previous.
func (m *overlayMixer) picture(t float64, video *image.RGBA, f transcode.RawFormat, previous *videoOverlay) (*videoOverlay, error) {
	for back, level := range map[*image.RGBA]byte{m.black: 0, m.gray: 128, m.white: 255} {
		for i := 0; i < len(back.Pix); i += 4 {
			back.Pix[i], back.Pix[i+1], back.Pix[i+2], back.Pix[i+3] = level, level, level, 255
		}
		if video != nil {
			draw.Draw(back, back.Rect, video, video.Rect.Min, draw.Over)
		}
	}
	m.layers.FrameOverLevels(t, m.black, m.gray, m.white)
	clear(m.plain.Pix)
	mix := &overlayMix{}
	stride := m.plain.Stride
	for y := 0; y+1 < f.Height; y += 2 {
		for x := 0; x+1 < f.Width; x += 2 {
			first := y*stride + 4*x
			pixels := [4]int{first, first + 4, first + stride, first + stride + 4}
			mixes := false
			for _, i := range pixels {
				if !mixesNormally(m.black.Pix[i:], m.gray.Pix[i:], m.white.Pix[i:]) {
					mixes = true
					break
				}
			}
			if mixes {
				if len(mix.at) >= f.Width*f.Height/16 {
					return nil, errOverlayMixTooLarge
				}
				mix.at = append(mix.at, uint32(y)<<16|uint32(x))
				for _, i := range pixels {
					for c := i; c < i+3; c++ {
						mix.levels = append(mix.levels, m.black.Pix[c], m.gray.Pix[c], m.white.Pix[c])
					}
				}
				continue
			}
			for _, i := range pixels {
				through := 255
				for c := i; c < i+3; c++ {
					m.plain.Pix[c] = m.black.Pix[c]
					through = min(through, max(0, int(m.white.Pix[c])-int(m.black.Pix[c])))
				}
				m.plain.Pix[i+3] = byte(255 - through)
			}
		}
	}
	out := cropOverlay(m.plain, f)
	if len(mix.at) > 0 {
		if out == nil {
			out = &videoOverlay{}
		}
		if previous != nil && mix.equal(previous.mix) {
			mix = previous.mix
		}
		out.mix = mix
	}
	return out, nil
}

// mixesNormally reports whether one alpha explains a pixel: the same share of
// each colour behind it shows through, whatever that colour is.
func mixesNormally(black, gray, white []byte) bool {
	low, high := 255, 0
	for c := range 3 {
		k := int(black[c])
		through := max(0, int(white[c])-k)
		low, high = min(low, through), max(high, through)
		if d := int(gray[c]) - k - (through*128+127)/255; d > mixTolerance || d < -mixTolerance {
			return false
		}
	}
	return high-low <= mixTolerance
}

func (m *overlayMix) size() int {
	if m == nil {
		return 0
	}
	return len(m.levels) + 4*len(m.at)
}

func (m *overlayMix) equal(other *overlayMix) bool {
	if m == nil || other == nil {
		return m == other
	}
	if len(m.at) != len(other.at) || !bytes.Equal(m.levels, other.levels) {
		return false
	}
	for i, at := range m.at {
		if other.at[i] != at {
			return false
		}
	}
	return true
}

// blend mixes the blocks with the programme in dst, with the numbers of
// compactOverlay for BT.709. It adds the change of each colour to the
// programme's own values, so what does not change keeps them.
func (m *overlayMix) blend(dst []byte, f transcode.RawFormat, fade byte) {
	if m == nil {
		return
	}
	luma := f.Width * f.Height
	for n, at := range m.at {
		x, y := int(at&0xffff), int(at>>16)
		chroma := y/2*(f.Width/2) + x/2
		ui, vi := luma+chroma, luma+luma/4+chroma
		if f.PixelFormat == "nv12" {
			ui = luma + 2*chroma
			vi = ui + 1
		}
		u, v := int(dst[ui])-128, int(dst[vi])-128
		tint := [3]int{459 * v, -55*u - 136*v, 541 * u}
		levels := m.levels[n*mixBlock:][:mixBlock]
		var sum [3]int
		for p := range 4 {
			j := (y+p/2)*f.Width + x + p%2
			light := 298*(int(dst[j])-16) + 128
			var change [3]int
			for c := range 3 {
				behind := max(0, min(255, (light+tint[c])>>8))
				level := levels[9*p+3*c:][:3]
				k, g, w := int(level[0]), int(level[1]), int(level[2])
				mixed := k + (g-k)*behind/128
				if behind >= 128 {
					mixed = g + (w-g)*(behind-128)/127
				}
				change[c] = (mixed - behind) * int(fade) / 255
				sum[c] += change[c]
			}
			dst[j] = byte(max(0, min(255, int(dst[j])+(47*change[0]+157*change[1]+16*change[2])/256)))
		}
		dst[ui] = byte(max(0, min(255, int(dst[ui])+(-26*sum[0]-87*sum[1]+112*sum[2])/1024)))
		dst[vi] = byte(max(0, min(255, int(dst[vi])+(112*sum[0]-102*sum[1]-10*sum[2])/1024)))
	}
}
