package raster

import (
	"bytes"
	"image"
	"testing"

	"github.com/braedonsaunders/ether/internal/onair/fonts"
	"github.com/braedonsaunders/ether/internal/onair/scene"
	"golang.org/x/image/font/opentype"
	"golang.org/x/image/font/sfnt"
)

// An uploaded font without one letter of a text keeps all its other letters.
func TestStremioUploadedFontKeepsItsLetters(t *testing.T) {
	const missing = "Ж"
	var uploaded *opentype.Font
	for _, id := range []string{"bungee", "orbitron", "specialelite", "archivoblack", "vt323", "fredoka"} {
		parsed, err := fonts.Parse(id)
		if err != nil {
			t.Fatal(err)
		}
		if index, _ := parsed.GlyphIndex(&sfnt.Buffer{}, []rune(missing)[0]); index == 0 {
			uploaded = parsed
			break
		}
	}
	if uploaded == nil {
		t.Fatal("every font has the letter")
	}
	const digest = "0123456789abcdef0123456789abcdef0123456789abcdef0123456789abcdef"
	draw := func(font, text string) *image.RGBA {
		doc := scene.Document{V: 1, Moment: "ident", Duration: 8, Layers: []scene.Layer{{ID: "a", Type: "text", Text: text, Font: font, X: 100.0, Y: 300.0, Size: 100.0, Fill: "#ffffff"}}}
		return Render(doc, Bindings{Fonts: map[string]*opentype.Font{digest: uploaded}}, 0, 1920, 1080)
	}
	left := func(img *image.RGBA, width int) []byte {
		var out []byte
		for y := range 1080 {
			out = append(out, img.Pix[img.PixOffset(0, y):img.PixOffset(width, y)]...)
		}
		return out
	}
	plain, mixed, spare := draw(digest, "now"), draw(digest, "now "+missing), draw("notosans", "now "+missing)
	end := cropPlate(plain).Rect.Max.X
	if end <= 100 {
		t.Fatal("no text was drawn")
	}
	if !bytes.Equal(left(plain, end), left(mixed, end)) {
		t.Error("a missing letter changed the font of the others")
	}
	if bytes.Equal(left(mixed, end), left(spare, end)) {
		t.Error("the text is in the spare font")
	}
	if cropPlate(mixed).Rect.Max.X <= end+10 {
		t.Error("the missing letter was not drawn")
	}
}
