package raster

import (
	"strings"
	"unicode/utf8"
)

// In a text box the letters are as large as the box allows, whatever the text's
// length. It stays on one line unless more are allowed. text-box.ts does the same.
const (
	boxFirstLine = .8   // from the top of a text to its first baseline, in letter sizes
	boxLineGap   = 1.15 // from one baseline to the next
)

func boxTextHeight(lines int, size float64) float64 {
	return size * (1 + boxLineGap*float64(max(1, lines)-1))
}

// fitTextBox returns the letters' size, as a multiple of size, and the lines.
// measure gives the width of a text at size, without tracking.
func fitTextBox(text string, w, h, size, track float64, maxLines int, measure func(string) float64) (float64, []string) {
	width := func(s string) float64 {
		return measure(s) + float64(max(0, utf8.RuneCountInString(s)-1))*track
	}
	paragraphs, widest := []string{}, 0.0
	for _, paragraph := range strings.Split(text, "\n") {
		line := strings.Join(strings.Fields(paragraph), " ")
		paragraphs = append(paragraphs, line)
		widest = max(widest, width(line))
	}
	largest := h / boxTextHeight(len(paragraphs), size)
	single := largest
	if widest*single > w {
		single = w / widest
	}
	if maxLines <= len(paragraphs) || single == largest {
		return single, paragraphs
	}
	for ratio := largest; ratio > single; ratio *= .99 {
		limit, fits, lines := w/ratio, true, []string{}
		for _, paragraph := range paragraphs {
			line := ""
			for _, word := range strings.Fields(paragraph) {
				if width(word) > limit {
					fits = false
				}
				if line == "" {
					line = word
				} else if width(line+" "+word) > limit {
					lines = append(lines, line)
					line = word
				} else {
					line += " " + word
				}
			}
			lines = append(lines, line)
		}
		if fits && len(lines) <= maxLines && boxTextHeight(len(lines), size*ratio) <= h {
			return ratio, lines
		}
	}
	return single, paragraphs
}

// typedLines keeps the first n characters, for text that is being typed.
func typedLines(lines []string, n int) []string {
	out := make([]string, len(lines))
	for i, line := range lines {
		letters := []rune(line)
		out[i] = string(letters[:max(0, min(len(letters), n))])
		n -= len(letters) + 1
	}
	return out
}
