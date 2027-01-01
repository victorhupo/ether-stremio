package livetv

import (
	"testing"
	"time"
)

type tenSecondGraphics struct{ testGraphics }

func (tenSecondGraphics) Duration(string, string) (time.Duration, bool) {
	return 10 * time.Second, true
}

// A scene that isn't a multiple of four seconds airs for just its length, and
// what comes after it starts right then.
func TestStremioSceneLastsItsSeconds(t *testing.T) {
	from := time.Date(2026, 11, 2, 0, 0, 0, 0, time.UTC)
	c := goldenChannel()
	c.Align = ""
	c.Look = &ChannelLook{LookID: "look", UpNext: true, Breaks: "between", Placement: "insert"}
	c.clipDuration = tenSecondGraphics{}.Duration
	all := Schedule(c, from, from.AddDate(0, 0, 1))
	scenes := 0
	for i, p := range all[:len(all)-1] {
		if p.Item.Slate != "upnext" {
			continue
		}
		scenes++
		if got := p.End.Sub(p.Start); got != 10*time.Second {
			t.Fatalf("the scene at %s lasts %s", p.Start, got)
		}
		if next := all[i+1]; !next.Start.Equal(p.End) {
			t.Fatalf("the scene ends at %s and %q starts at %s", p.End, next.Item.Title, next.Start)
		}
	}
	if scenes == 0 {
		t.Fatal("no scene in the schedule")
	}
}
