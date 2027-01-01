package raster

import (
	"image"
	"slices"
	"testing"
	"unicode/utf8"

	"github.com/braedonsaunders/ether/internal/onair/scene"
)

// The same cases are in text-box.test.ts: the editor and the channel must agree.
func TestStremioTextBoxFits(t *testing.T) {
	measure := func(s string) float64 { return float64(utf8.RuneCountInString(s)) * 10 }
	for _, c := range []struct {
		text     string
		w, h     float64
		maxLines int
		ratio    [2]float64
		lines    []string
	}{
		{"Up next", 200, 20, 0, [2]float64{1, 1}, []string{"Up next"}},
		{"Up next", 700, 60, 0, [2]float64{3, 3}, []string{"Up next"}},
		{"The Suite Life", 70, 40, 0, [2]float64{.5, .5}, []string{"The Suite Life"}},
		{"The Suite Life", 100, 43, 2, [2]float64{.98, 1}, []string{"The Suite", "Life"}},
		{"The Suite Life", 700, 40, 2, [2]float64{2, 2}, []string{"The Suite Life"}},
		{"Extraordinary", 65, 43, 3, [2]float64{.5, .5}, []string{"Extraordinary"}},
		{"Now\nNext", 200, 43, 0, [2]float64{1, 1}, []string{"Now", "Next"}},
		{"", 200, 20, 0, [2]float64{1, 1}, []string{""}},
	} {
		ratio, lines := fitTextBox(c.text, c.w, c.h, 20, 0, c.maxLines, measure)
		if ratio < c.ratio[0]-1e-9 || ratio > c.ratio[1]+1e-9 || !slices.Equal(lines, c.lines) {
			t.Errorf("%q in %vx%v: %v %q", c.text, c.w, c.h, ratio, lines)
		}
	}
	if got := typedLines([]string{"The Suite", "Life"}, 12); !slices.Equal(got, []string{"The Suite", "Li"}) {
		t.Errorf("typed %q", got)
	}
}

func TestStremioTextBoxHoldsLongTitles(t *testing.T) {
	const x, y, w, h = 600.0, 400.0, 500.0, 90.0
	draw := func(text, align, valign string) image.Rectangle {
		anchor := map[string]float64{"": x, "center": x + w/2, "right": x + w}[align]
		doc := scene.Document{V: 1, Moment: "lowerthird", Duration: 8, Layers: []scene.Layer{{ID: "title", Type: "text", Text: text, Font: "inter", X: anchor, Y: y, W: w, H: h, Size: 60.0, Fit: "box", Align: align, VAlign: valign, Fill: "#ffffff"}}}
		return cropPlate(Render(doc, Bindings{}, 0, 1920, 1080)).Rect
	}
	box := image.Rect(int(x)-4, int(y)-4, int(x+w)+4, int(y+h)+4)
	for _, align := range []string{"", "center", "right"} {
		for _, text := range []string{"Zack", "Zack & Cody: Gêmeos em Ação e uma aventura muito mais comprida do que o normal"} {
			if ink := draw(text, align, ""); ink.Empty() || !ink.In(box) {
				t.Errorf("%q, aligned %q, is drawn in %v, outside %v", text, align, ink, box)
			}
		}
	}
	left, right := draw("Zack", "", ""), draw("Zack", "right", "")
	if left.Min.X > int(x)+10 || right.Max.X < int(x+w)-10 {
		t.Errorf("left at %v, right at %v", left, right)
	}
	if small, large := left, draw("Zack & Cody em Ação", "", ""); small.Dy() < 55 || large.Dx() < int(w)-25 {
		t.Errorf("a short title is drawn in %v and a long one in %v, smaller than the box", small, large)
	}
	top, middle, bottom := draw("Zack & Cody em Ação", "", "top"), draw("Zack & Cody em Ação", "", "middle"), draw("Zack & Cody em Ação", "", "bottom")
	if top.Min.Y >= middle.Min.Y || middle.Min.Y >= bottom.Min.Y {
		t.Errorf("top %v, middle %v, bottom %v", top, middle, bottom)
	}
}
