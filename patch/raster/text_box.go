package raster

import (
	"strings"
	"unicode/utf8"
)

// A text box holds its text whatever its length: the lines break at the box's
// width, and the letters shrink until every line fits. text-box.ts does the same.
const (
	boxFirstLine = .8   // from the top of a text to its first baseline, in letter sizes
	boxLineGap   = 1.15 // from one baseline to the next
)

func boxTextHeight(lines int, size float64) float64 {
	return size * (1 + boxLineGap*float64(max(1, lines)-1))
}

// fitTextBox returns how much smaller than size the letters are, and the lines.
// measure gives the width of a word at size, without tracking.
func fitTextBox(text string, w, h, size, track float64, maxLines int, measure func(string) float64) (float64, []string) {
	type word struct {
		text  string
		width float64
	}
	space := measure(" ") + 2*track
	paragraphs := [][]word{}
	for _, paragraph := range strings.Split(text, "\n") {
		words := []word{}
		for _, s := range strings.Fields(paragraph) {
			words = append(words, word{s, measure(s) + float64(utf8.RuneCountInString(s)-1)*track})
		}
		paragraphs = append(paragraphs, words)
	}
	for ratio := 1.0; ; ratio *= .99 {
		limit, fits, lines := (w+.5)/ratio, true, []string{}
		for _, words := range paragraphs {
			line, width := "", 0.0
			for _, next := range words {
				if next.width > limit {
					fits = false
				}
				if line != "" && width+space+next.width > limit {
					lines = append(lines, line)
					line, width = next.text, next.width
				} else if line == "" {
					line, width = next.text, next.width
				} else {
					line, width = line+" "+next.text, width+space+next.width
				}
			}
			lines = append(lines, line)
		}
		if boxTextHeight(len(lines), size*ratio) > h+.5 || (maxLines > 0 && len(lines) > maxLines) {
			fits = false
		}
		if fits || ratio < .05 {
			return ratio, lines
		}
	}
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
