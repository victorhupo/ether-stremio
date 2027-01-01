package livetv

import (
	"testing"
	"time"

	"github.com/braedonsaunders/ether/internal/core"
)

type speakingGraphics struct{ testGraphics }

func (speakingGraphics) Narrated(r core.ClipRequest) bool { return r.Moment == "upnext" }

// The voice says the programme that starts after the scene and the one after
// it, and its phrases are asked for while somebody watches.
func TestStremioNarrationNamesTheProgrammes(t *testing.T) {
	now := time.Unix(1_700_000_000, 0).UTC()
	at := func(minutes int) time.Time { return now.Add(time.Duration(minutes) * time.Minute) }
	show := func(key core.RatingKey, title string, from, to int, offset time.Duration) Programme {
		return Programme{Item: Item{Key: key, Title: title}, Start: at(from), End: at(to), sourceOffset: offset}
	}
	a, b := core.MovieKey(1), core.MovieKey(2)
	for name, c := range map[string]struct {
		ps          []Programme
		next, later string
	}{
		"two programmes": {[]Programme{show(a, "Antes", -5, 0, 0), {Item: Item{Slate: "upnext"}, Start: at(0), End: at(1)}, show(a, "Grachi", 1, 2, 0), show(b, "Raven", 2, 3, 0)}, "Grachi", "Raven"},
		"cut by a break": {[]Programme{show(a, "Grachi", 1, 2, time.Minute), {Item: Item{Slate: "break"}, Start: at(2), End: at(3)}, show(a, "Grachi", 3, 4, 2*time.Minute), show(b, "Raven", 4, 5, 0)}, "Grachi", "Raven"},
		"two in a row":   {[]Programme{show(a, "Grachi", 1, 2, 0), show(b, "Grachi", 2, 3, 0)}, "Grachi", "Grachi"},
		"the last one":   {[]Programme{show(a, "Grachi", 1, 2, 0)}, "Grachi", ""},
		"nothing":        {nil, "", ""},
	} {
		if gotNext, gotLater := namesAfter(c.ps, at(1)); gotNext != c.next || gotLater != c.later {
			t.Errorf("%s: %q and %q", name, gotNext, gotLater)
		}
	}

	s := testService(t, Options{Graphics: speakingGraphics{}, Now: func() time.Time { return now }})
	c := testChannel()
	c.Mode, c.Epoch = "order", now.Add(-time.Minute)
	c.Look = &ChannelLook{LookID: "look", UpNext: true, Placement: "insert"}
	c.Items = []Item{
		{Key: a, Title: "Grachi", MediaType: "movie", DurationMS: 10 * 60000},
		{Key: b, Title: "Raven", MediaType: "movie", DurationMS: 12 * 60000},
	}
	c, err := s.SaveChannel(t.Context(), c)
	if err != nil {
		t.Fatal(err)
	}
	card := Programme{Start: now, End: now.Add(8 * time.Second), Item: Item{Slate: "upnext"}}
	// The voice says what the card shows, even from a snapshot that ends early.
	shown := s.clipRequest(c, card).Bind
	if shown["next.title"] == "" || shown["narration.next"] != shown["next.title"] || shown["narration.later"] != shown["later.title"] {
		t.Errorf("the voice and the card differ: %v", shown)
	}
	if r := s.clipRequest(c, card, nil); r.Bind["narration.next"] != shown["narration.next"] || r.Bind["narration.later"] != shown["narration.later"] {
		t.Errorf("names with a short snapshot: %v", r.Bind)
	}
	// What was on before the scene, and what goes on after a break.
	before, _ := s.clipItem(c, card, "now")
	if shown["narration.now"] == "" || shown["narration.now"] != before.Title {
		t.Errorf("now playing is %q, want %q", shown["narration.now"], before.Title)
	}
	if got := s.nameBefore(c, Programme{Start: card.Start, End: card.End, Item: Item{Slate: "back"}}, "Raven"); got != "Raven" {
		t.Errorf("back from a break with %q", got)
	}
	card.Item.Slate = "ident"
	if r := s.clipRequest(c, card); r.Bind["narration.next"] != "" {
		t.Errorf("a scene without a voice has its names: %v", r.Bind)
	}
	if list := s.NarrationRequests(t.Context()); len(list) != 0 {
		t.Errorf("%d phrases with nobody watching", len(list))
	}
	s.mu.Lock()
	s.sessions["viewer"] = &session{ctx: t.Context(), cancel: func() {}, info: SessionInfo{ID: "viewer", Channel: Channel{ID: c.ID}}}
	s.mu.Unlock()
	t.Cleanup(func() {
		s.mu.Lock()
		delete(s.sessions, "viewer")
		s.mu.Unlock()
	})
	list := s.NarrationRequests(t.Context())
	if len(list) < 4 || len(list) > 8 {
		t.Fatalf("%d phrases for the next hour", len(list))
	}
	last := now
	for _, r := range list {
		if r.Moment != "upnext" || !r.Boundary.After(last) || r.Bind["narration.next"] == "" || r.Bind["narration.next"] == r.Bind["narration.later"] || r.Bind["narration.next"] != r.Bind["next.title"] {
			t.Errorf("phrase at %s: %v", r.Boundary, r.Bind)
		}
		last = r.Boundary
	}
}
