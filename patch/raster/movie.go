package raster

import (
	"image"
	"image/color"
	"math"

	"github.com/braedonsaunders/ether/internal/onair/scene"
)

// Movie is the picture that a video layer shows now. Whoever draws the scene
// changes it between two pictures and counts Version up.
type Movie struct {
	Picture *image.RGBA // nil while there is nothing to show
	Version int
}

// MovieKey names a layer's Movie in Bindings.Assets.
func MovieKey(layer string) string { return "video:" + layer }

func (m *Movie) ColorModel() color.Model { return color.RGBAModel }

func (m *Movie) Bounds() image.Rectangle {
	if m.Picture == nil {
		return image.Rectangle{}
	}
	return m.Picture.Rect
}

func (m *Movie) At(x, y int) color.Color {
	if m.Picture == nil {
		return color.RGBA{}
	}
	return m.Picture.At(x, y)
}

// movieVersions changes with the picture of any of the scene's videos.
func (s *Sequence) movieVersions() int {
	sum := 0
	for _, asset := range s.bind.Assets {
		if m, ok := asset.(*Movie); ok {
			sum += m.Version
		}
	}
	return sum
}

// movie is sample for a picture that is new every time, so it has to be quick.
func (r *render) movie(dst *image.RGBA, l scene.Layer, inv matrix, w, h float64) {
	m, _ := r.b.Assets[MovieKey(l.ID)].(*Movie)
	if m == nil || m.Picture == nil || m.Picture.Rect.Empty() {
		return
	}
	src := m.Picture
	width, height := src.Rect.Dx(), src.Rect.Dy()
	scale := max(w/float64(width), h/float64(height))
	if l.Fit == "contain" {
		scale = min(w/float64(width), h/float64(height))
	}
	// What of the layer the video covers.
	left, top := max(0, (w-float64(width)*scale)/2), max(0, (h-float64(height)*scale)/2)
	columns := dst.Rect.Dx()
	parallelLines(dst.Rect.Dy(), func(lo, hi int) {
		for row := lo; row < hi; row++ {
			out := dst.Pix[row*dst.Stride:][:4*columns]
			p := inv.point(point{float64(dst.Rect.Min.X) + .5, float64(dst.Rect.Min.Y+row) + .5})
			for i := 0; i < len(out); i, p.x, p.y = i+4, p.x+inv.a, p.y+inv.b {
				if p.x < left || p.y < top || p.x >= w-left || p.y >= h-top {
					continue
				}
				x := int(math.Floor(((p.x-w/2)/scale + float64(width)/2 - .5) * 256))
				y := int(math.Floor(((p.y-h/2)/scale + float64(height)/2 - .5) * 256))
				x, y = max(0, min(x, (width-1)*256)), max(0, min(y, (height-1)*256))
				fx, fy := x&255, y&255
				at := y>>8*src.Stride + 4*(x>>8)
				if fx == 0 && fy == 0 {
					copy(out[i:i+4], src.Pix[at:at+4])
					continue
				}
				right, below := 0, 0
				if fx > 0 {
					right = 4
				}
				if fy > 0 {
					below = src.Stride
				}
				a, b := src.Pix[at:][:right+4], src.Pix[at+below:][:right+4]
				for c := range 4 {
					upper := int(a[c])*(256-fx) + int(a[right+c])*fx
					lower := int(b[c])*(256-fx) + int(b[right+c])*fx
					out[i+c] = byte((upper*(256-fy) + lower*fy + 1<<15) >> 16)
				}
			}
		}
	})
}
