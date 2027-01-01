package onair

import (
	"math"
	"strconv"
	"strings"
)

const defaultKeyColor = "#00ff00"

// ColorKey makes one colour of a video transparent. The editor's preview uses
// the same numbers (web/src/pages/livetv/onair/color-key.ts).
type ColorKey struct {
	flat       bool   // a white, black or gray: distance counts instead of hue
	color      [3]int // red, green and blue
	turn       [3]int // what green, blue and red give to the "green" of the turned colours, in 1/4096
	low, ramp  int    // the colour starts to go at low and is gone at low+ramp
	leastShare int    // of the colour in a pixel, in 1/255, so that dark and pale things stay
}

func validKeyColor(s string) bool {
	if len(s) != 7 || s[0] != '#' {
		return false
	}
	_, err := strconv.ParseUint(s[1:], 16, 32)
	return err == nil
}

// NewColorKey returns the key for a "#rrggbb" colour, green by default, and a
// strength from 1 to 100, 50 by default.
func NewColorKey(color string, strength int) *ColorKey {
	if !validKeyColor(color) {
		color = defaultKeyColor
	}
	if strength <= 0 {
		strength = 50
	}
	strength = min(100, strength)
	between := func(weak, normal, strong int) int {
		if strength <= 50 {
			return weak + (normal-weak)*strength/50
		}
		return normal + (strong-normal)*(strength-50)/50
	}
	value, _ := strconv.ParseUint(color[1:], 16, 32)
	r, g, b := int(value>>16), int(value>>8&255), int(value&255)
	k := &ColorKey{color: [3]int{r, g, b}}
	// Turn the hues until the chosen one is green. What it has above the
	// other two colours is then what has to go.
	across := float64(b - r)
	along := float64(g) - float64(r+b)/2
	if length := math.Sqrt(along*along + .75*across*across); length > 0 {
		third, cos, sin := 1.0/3, along/length, across/(2*length)
		for i, v := range [3]float64{third + 2*third*cos, third - third*cos + sin, third - third*cos - sin} {
			k.turn[i] = int(math.Floor(v*4096 + .5))
		}
	}
	excess, share := k.excess(r, g, b)
	if max(r, g, b)-min(r, g, b) < 32 || excess < 32 || share < 52 {
		k.flat, k.low, k.ramp = true, between(2, 20, 100), 32
		return k
	}
	normal := min(16, excess*3/10)
	k.low, k.ramp = between(normal, normal, normal/4), min(32, excess*4/10)
	usual := max(0, min(77, share-60))
	k.leastShare = between(max(usual, share-60), usual, min(usual, 10))
	return k
}

// excess is how much of the chosen colour a pixel has, and its share of the pixel.
func (k *ColorKey) excess(r, g, b int) (int, int) {
	a, c, e := k.turn[0], k.turn[1], k.turn[2]
	green := (a*g + c*b + e*r) >> 12
	blue := (a*b + c*r + e*g) >> 12
	red := (a*r + c*g + e*b) >> 12
	excess := green - max(red, blue)
	return excess, excess * 255 / max(1, green)
}

// Apply reads straight RGBA pixels from src and writes them premultiplied to dst.
func (k *ColorKey) Apply(dst, src []byte) {
	for i := 0; i+3 < len(src) && i+3 < len(dst); i += 4 {
		r, g, b, a := int(src[i]), int(src[i+1]), int(src[i+2]), int(src[i+3])
		gone := 0
		if k.flat {
			away := max(max(r-k.color[0], k.color[0]-r), max(g-k.color[1], k.color[1]-g), max(b-k.color[2], k.color[2]-b))
			gone = min((k.low+k.ramp-away)*255/k.ramp, 255)
		} else if excess, share := k.excess(r, g, b); excess > k.low {
			gone = min((excess-k.low)*255/k.ramp, (share-k.leastShare)*5, 255)
			if gone > 0 {
				spill := excess * min(255, 2*gone) / 255
				turned := func(part int) int { return part * spill >> 12 }
				g = max(0, min(255, g-turned(k.turn[0])))
				b = max(0, min(255, b-turned(k.turn[1])))
				r = max(0, min(255, r-turned(k.turn[2])))
			}
		}
		if gone > 0 {
			if a = a * (255 - gone) / 255; a < 12 {
				a = 0
			}
		}
		if a == 255 {
			dst[i], dst[i+1], dst[i+2], dst[i+3] = byte(r), byte(g), byte(b), 255
			continue
		}
		dst[i], dst[i+1], dst[i+2], dst[i+3] = byte(r*a/255), byte(g*a/255), byte(b*a/255), byte(a)
	}
}

// key is nil when the video keeps all its colours.
func (v SceneVideo) key() *ColorKey {
	if !v.KeyGreen {
		return nil
	}
	return NewColorKey(v.KeyColor, v.KeyStrength)
}

func (v SceneVideo) validKey() bool {
	return (v.KeyColor == "" || validKeyColor(v.KeyColor)) && v.KeyStrength >= 0 && v.KeyStrength <= 100
}

// repairKeyFields drops a colour or strength of a stored video that has no meaning.
func repairKeyFields(video map[string]any) {
	color, _ := video["keyColor"].(string)
	if color = strings.ToLower(strings.TrimSpace(color)); validKeyColor(color) {
		video["keyColor"] = color
	} else {
		delete(video, "keyColor")
	}
	strength, _ := video["keyStrength"].(float64)
	if strength = math.Round(strength); strength > 0 {
		video["keyStrength"] = min(100, strength)
	} else {
		delete(video, "keyStrength")
	}
}
