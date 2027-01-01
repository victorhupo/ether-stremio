package livetv

import (
	"bytes"
	"testing"
	"time"

	"github.com/braedonsaunders/ether/internal/transcode"
)

// The corner logo leaves for the lower third, at both of its showings, and
// comes back after it.
func TestStremioCornerLogoYieldsToTheLowerThird(t *testing.T) {
	f := transcode.RawFormat{Width: 16, Height: 16}
	picture := func(x int) *videoOverlay {
		full := func(n int) []byte { return bytes.Repeat([]byte{255}, n) }
		o := &videoOverlay{y: full(4), a: full(4), u: full(1), v: full(1), uvA: full(1)}
		o.rect.Min.X, o.rect.Max.X, o.rect.Max.Y = x, x+2, 2
		return o
	}
	start := time.Date(2026, 12, 31, 20, 0, 0, 0, time.UTC)
	half := 15 * time.Minute
	logo := func(o *programmeOverlays, age time.Duration) int {
		frame := make([]byte, 16*16*3/2)
		o.blend(frame, f, start.Add(age), start, start.Add(2*half))
		return int(frame[0])
	}
	check := func(name string, o *programmeOverlays, span time.Duration) {
		t.Helper()
		for _, from := range []time.Duration{0, half} {
			if from > 0 {
				if got := logo(o, from-time.Second); got != 255 {
					t.Errorf("%s: the logo leaves too early (%d)", name, got)
				}
				if got := logo(o, from-250*time.Millisecond); got < 90 || got > 165 {
					t.Errorf("%s: the logo does not fade out (%d)", name, got)
				}
			}
			for _, age := range []time.Duration{0, time.Second, span / 2, span - 50*time.Millisecond} {
				if got := logo(o, from+age); got != 0 {
					t.Errorf("%s: the logo is over the lower third at %s (%d)", name, age, got)
				}
			}
			if got := logo(o, from+span+250*time.Millisecond); got < 90 || got > 165 {
				t.Errorf("%s: the logo does not fade in (%d)", name, got)
			}
			if got := logo(o, from+span+time.Second); got != 255 {
				t.Errorf("%s: the logo does not come back (%d)", name, got)
			}
		}
	}
	check("still", &programmeOverlays{bug: picture(0), lower: picture(8)}, overlayStillSpan)
	for _, span := range []time.Duration{4 * time.Second, 12 * time.Second} {
		moving := &programmeOverlays{bug: picture(0), lower: picture(8)}
		reel := overlayReel{pictures: []*videoOverlay{picture(8), nil}, fps: 0.25}
		moving.motion = &animatedOverlay{life: t.Context(), span: span, still: true, reel: reel}
		for _, age := range []time.Duration{0, span / 2, span + 250*time.Millisecond, span + time.Second} {
			got := logo(moving, age)
			if want := age > span; (got > 0) != want {
				t.Errorf("moving for %s: logo %d at %s", span, got, age)
			}
		}
	}
	alone := &programmeOverlays{bug: picture(0)}
	for _, age := range []time.Duration{0, time.Second, half} {
		if got := logo(alone, age); got != 255 {
			t.Errorf("without a lower third the logo is %d at %s", got, age)
		}
	}
}
