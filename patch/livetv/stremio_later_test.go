package livetv

import (
	"maps"
	"testing"
	"time"

	"github.com/braedonsaunders/ether/internal/core"
)

// On air, a scene gets the next minutes of the channel, where the programme
// after the next one hasn't started yet. It is shown all the same.
func TestStremioLaterIsKnownOnAir(t *testing.T) {
	now := time.Unix(1_700_000_000, 0).UTC()
	s := testService(t, Options{Graphics: testGraphics{}, Now: func() time.Time { return now }})
	c := testChannel()
	c.Mode, c.Epoch = "order", now.Add(-time.Minute)
	c.Look = &ChannelLook{LookID: "look", UpNext: true, Placement: "insert"}
	c.Items = []Item{
		{Key: core.MovieKey(1), Title: "Grachi", MediaType: "movie", DurationMS: 30 * 60000},
		{Key: core.MovieKey(2), Title: "Raven", MediaType: "movie", DurationMS: 40 * 60000},
		{Key: core.MovieKey(3), Title: "Lizzie", MediaType: "movie", DurationMS: 50 * 60000},
	}
	c, err := s.SaveChannel(t.Context(), c)
	if err != nil {
		t.Fatal(err)
	}
	var card Programme
	for _, p := range Schedule(s.graphicsChannel(c), now, now.Add(4*time.Hour)) {
		if p.Item.Slate == "upnext" && p.Start.After(now) {
			card = p
			break
		}
	}
	if card.Start.IsZero() {
		t.Fatal("no scene between programmes")
	}
	want := s.clipRequest(c, card)
	if want.Bind["next.title"] == "" || want.Bind["later.title"] == "" || want.Bind["later.title"] == want.Bind["next.title"] {
		t.Fatalf("the whole schedule: %v", want.Bind)
	}
	short := Schedule(s.graphicsChannel(c), card.Start, card.Start.Add(12*time.Minute))
	if next, later := namesAfter(short, card.End); next == "" || later != "" {
		t.Fatalf("the short schedule has %q and %q", next, later)
	}
	if got := s.clipRequest(c, card, short); !maps.Equal(got.Bind, want.Bind) || !maps.Equal(got.Art, want.Art) {
		t.Errorf("on air: %v %v, want %v %v", got.Bind, got.Art, want.Bind, want.Art)
	}
}
