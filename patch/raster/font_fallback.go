package raster

import (
	"image"

	"golang.org/x/image/font"
	"golang.org/x/image/font/opentype"
	"golang.org/x/image/font/sfnt"
	"golang.org/x/image/math/fixed"
)

// newFace is the face of parsed. With spare, only the characters that parsed
// does not have are drawn in spare, as a browser does.
func newFace(parsed, spare *opentype.Font, options *opentype.FaceOptions) (font.Face, error) {
	face, err := opentype.NewFace(parsed, options)
	if err != nil {
		return nil, err
	}
	if spare == nil {
		return face, nil
	}
	other, err := opentype.NewFace(spare, options)
	if err != nil {
		return face, nil
	}
	return &mixedFace{Face: face, spare: other, parsed: parsed}, nil
}

type mixedFace struct {
	font.Face
	spare  font.Face
	parsed *opentype.Font
	buffer sfnt.Buffer
}

func (f *mixedFace) has(r rune) bool {
	index, err := f.parsed.GlyphIndex(&f.buffer, r)
	return err == nil && index != 0
}

func (f *mixedFace) of(r rune) font.Face {
	if f.has(r) {
		return f.Face
	}
	return f.spare
}

func (f *mixedFace) Glyph(dot fixed.Point26_6, r rune) (image.Rectangle, image.Image, image.Point, fixed.Int26_6, bool) {
	return f.of(r).Glyph(dot, r)
}

func (f *mixedFace) GlyphBounds(r rune) (fixed.Rectangle26_6, fixed.Int26_6, bool) {
	return f.of(r).GlyphBounds(r)
}

func (f *mixedFace) GlyphAdvance(r rune) (fixed.Int26_6, bool) {
	return f.of(r).GlyphAdvance(r)
}

func (f *mixedFace) Kern(a, b rune) fixed.Int26_6 {
	if f.has(a) && f.has(b) {
		return f.Face.Kern(a, b)
	}
	return 0
}

func (f *mixedFace) Close() error {
	_ = f.spare.Close()
	return f.Face.Close()
}
