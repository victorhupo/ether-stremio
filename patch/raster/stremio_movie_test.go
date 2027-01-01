package raster

import (
	"image"
	"image/color"
	"testing"

	"github.com/braedonsaunders/ether/internal/onair/scene"
)

// A video is drawn in its place among the other layers, and again only when
// its picture changes.
func TestStremioVideoIsALayer(t *testing.T) {
	red, blue, green, white := color.RGBA{255, 0, 0, 255}, color.RGBA{0, 0, 255, 255}, color.RGBA{0, 255, 0, 255}, color.RGBA{255, 255, 255, 255}
	picture := func(left, right color.RGBA) *image.RGBA {
		im := image.NewRGBA(image.Rect(0, 0, 40, 40))
		for y := range 40 {
			for x := range 40 {
				if x < 20 {
					im.SetRGBA(x, y, left)
				} else {
					im.SetRGBA(x, y, right)
				}
			}
		}
		return im
	}
	movie := &Movie{Picture: picture(red, blue), Version: 1}
	doc := scene.Document{V: 1, Moment: "ident", Duration: 4, Poster: 2, Layers: []scene.Layer{
		{ID: "ground", Type: "rect", X: 0.0, Y: 0.0, W: 1920.0, H: 1080.0, Fill: "#00ff00"},
		{ID: "film", Type: "video", X: 480.0, Y: 270.0, W: 960.0, H: 540.0, Fit: "contain"},
		{ID: "front", Type: "rect", X: 700.0, Y: 300.0, W: 100.0, H: 100.0, Fill: "#ffffff"},
	}}
	bind := Bindings{Assets: map[string]image.Image{MovieKey("film"): movie}}
	check := func(what string, im *image.RGBA, want map[image.Point]color.RGBA) {
		t.Helper()
		for at, c := range want {
			if got := im.RGBAAt(at.X/10, at.Y/10); got != c {
				t.Errorf("%s: %v at %v, want %v", what, got, at, c)
			}
		}
	}
	s := NewSequence(doc, bind, 192, 108)
	first := s.Frame(1)
	check("whole", first, map[image.Point]color.RGBA{
		{100, 100}: green, {500, 540}: green, {1400, 540}: green, // beside the square video
		{720, 600}: red, {1200, 600}: blue, {750, 350}: white,
	})
	if s.Frame(1) != first || s.Frame(1.5) != first {
		t.Error("the same picture is drawn twice")
	}
	movie.Picture = picture(blue, red)
	movie.Version++
	check("next", s.Frame(1.5), map[image.Point]color.RGBA{{720, 600}: blue, {1200, 600}: red, {750, 350}: white})

	doc.Layers[1].Fit = "cover"
	movie.Picture = picture(red, blue)
	check("cover", Render(doc, bind, 1, 192, 108), map[image.Point]color.RGBA{{500, 540}: red, {1400, 540}: blue, {1500, 540}: green, {720, 900}: green})
	movie.Picture = nil
	check("nothing yet", Render(doc, bind, 1, 192, 108), map[image.Point]color.RGBA{{500, 540}: green})
}
