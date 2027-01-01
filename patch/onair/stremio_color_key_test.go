package onair

import "testing"

// The same cases are in color-key.test.ts: the editor and the channel must agree.
var colorKeyCases = []struct {
	name     string
	color    string
	strength int
	in       [3]byte
	want     [4]byte // not premultiplied
}{
	{"a green screen", "", 0, [3]byte{0, 177, 64}, [4]byte{0, 64, 64, 0}},
	{"pure green", "", 0, [3]byte{0, 255, 0}, [4]byte{0, 0, 0, 0}},
	{"white", "", 0, [3]byte{255, 255, 255}, [4]byte{255, 255, 255, 255}},
	{"black with noise", "", 0, [3]byte{0, 12, 2}, [4]byte{0, 12, 2, 255}},
	{"yellow", "", 0, [3]byte{255, 255, 0}, [4]byte{255, 255, 0, 255}},
	{"cyan", "", 0, [3]byte{0, 200, 220}, [4]byte{0, 200, 220, 255}},
	{"the edge of white", "", 0, [3]byte{160, 255, 160}, [4]byte{160, 188, 160, 165}},
	{"a blue screen", "#0047bb", 50, [3]byte{0, 71, 187}, [4]byte{32, 32, 32, 0}},
	{"white before blue", "#0047bb", 50, [3]byte{255, 255, 255}, [4]byte{255, 255, 255, 255}},
	{"skin before blue", "#0047bb", 50, [3]byte{220, 170, 140}, [4]byte{220, 170, 140, 255}},
	{"the edge of skin before blue", "#0047bb", 50, [3]byte{110, 120, 164}, [4]byte{110, 120, 164, 255}},
	{"a magenta screen", "#ff00ff", 50, [3]byte{250, 8, 240}, [4]byte{96, 86, 86, 0}},
	{"red before magenta", "#ff00ff", 50, [3]byte{220, 20, 30}, [4]byte{220, 20, 30, 255}},
	{"a pale green, weakly", "#78b478", 1, [3]byte{120, 180, 120}, [4]byte{120, 120, 120, 0}},
	{"another green, weakly", "#00b140", 1, [3]byte{30, 160, 60}, [4]byte{42, 101, 46, 180}},
	{"another green, strongly", "#00b140", 100, [3]byte{30, 160, 60}, [4]byte{50, 58, 36, 0}},
	{"shadow on green", "#00b140", 50, [3]byte{20, 60, 30}, [4]byte{27, 29, 23, 120}},
	{"shadow on green, strongly", "#00b140", 100, [3]byte{20, 60, 30}, [4]byte{27, 29, 23, 24}},
	{"a white screen", "#ffffff", 50, [3]byte{250, 249, 252}, [4]byte{250, 249, 252, 0}},
	{"gray before white", "#ffffff", 50, [3]byte{128, 128, 128}, [4]byte{128, 128, 128, 255}},
	{"a light gray before white", "#ffffff", 50, [3]byte{220, 221, 219}, [4]byte{220, 221, 219, 128}},
	{"a light gray before white, strongly", "#ffffff", 100, [3]byte{220, 221, 219}, [4]byte{220, 221, 219, 0}},
	{"a black screen", "#000000", 50, [3]byte{6, 4, 8}, [4]byte{6, 4, 8, 0}},
	{"red before black", "#000000", 50, [3]byte{200, 30, 30}, [4]byte{200, 30, 30, 255}},
}

func TestStremioColorKey(t *testing.T) {
	for _, c := range colorKeyCases {
		var got [4]byte
		NewColorKey(c.color, c.strength).Apply(got[:], []byte{c.in[0], c.in[1], c.in[2], 255})
		want, a := c.want, int(c.want[3])
		for i := range 3 {
			want[i] = byte(int(want[i]) * a / 255)
		}
		if got != want {
			t.Errorf("%s: %v became %v, want %v", c.name, c.in, got, want)
		}
	}
}

// Whatever colour is taken from the video, it goes at any strength.
func TestStremioColorKeyRemovesTheChosenColor(t *testing.T) {
	for value := 0; value <= 0xffffff; value += 0x1f3d {
		r, g, b := byte(value>>16), byte(value>>8), byte(value)
		color := [3]byte{r, g, b}
		for _, strength := range []int{1, 25, 50, 75, 100} {
			var got [4]byte
			NewColorKey(hexColor(color), strength).Apply(got[:], []byte{r, g, b, 255})
			if got[3] > 40 {
				t.Fatalf("%v stays at strength %d: %v", color, strength, got)
			}
		}
	}
}

func hexColor(c [3]byte) string {
	const digits = "0123456789abcdef"
	s := []byte{'#'}
	for _, v := range c {
		s = append(s, digits[v>>4], digits[v&15])
	}
	return string(s)
}
