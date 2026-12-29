package livetv

import (
	"testing"
	"time"

	"github.com/braedonsaunders/ether/internal/core"
)

// A channel saved with only its episodes' names lists the series in the guide
// and on its own screens. A movie keeps its title.
func TestStremioChannelNamesTheSeries(t *testing.T) {
	now := time.Unix(1_700_000_000, 0).UTC()
	episode, movie := core.EpisodeKey(7, 1, 3), core.MovieKey(9)
	titles := map[core.RatingKey]*core.Title{
		episode: {Key: episode, Type: core.TypeEpisode, Title: "Give It Up", ShowKey: core.ShowKey(7), ShowTitle: "Dance Show", Season: 1, Episode: 3, Runtime: 23 * time.Minute},
		movie:   {Key: movie, Type: core.TypeMovie, Title: "A Film", Runtime: 90 * time.Minute},
	}
	s := testService(t, Options{Catalog: &policyCatalog{titles: titles}, Graphics: testGraphics{}, Now: func() time.Time { return now }})
	c := testChannel()
	c.Mode, c.Epoch = "order", now.Add(-time.Minute)
	c.Look = &ChannelLook{LookID: "look", UpNext: true, Placement: "insert"}
	c.Items = []Item{
		{Key: movie, Title: "A Film", MediaType: "movie", DurationMS: 90 * 60000},
		{Key: episode, Title: "Give It Up", ShowKey: core.ShowKey(7), MediaType: "episode", Season: 1, Episode: 3, DurationMS: 23 * 60000},
	}
	c, err := s.SaveChannel(t.Context(), c)
	if err != nil {
		t.Fatal(err)
	}
	if err = s.refreshVirtualGuide(t.Context()); err != nil {
		t.Fatal(err)
	}
	for _, kind := range []string{"raw", "guide", "playback"} {
		seen := map[core.RatingKey]bool{}
		for _, p := range s.virtualProgrammes(c, now, now.Add(4*time.Hour), kind) {
			switch p.Item.Key {
			case episode:
				if p.Item.Title != "Dance Show" || p.Item.ShowTitle != "Dance Show" || p.Item.EpisodeTitle != "Give It Up" || ProgrammeMeta(p.Item) != "S1 E3 · Give It Up" {
					t.Errorf("%s: %+v", kind, p.Item)
				}
			case movie:
				if p.Item.Title != "A Film" || p.Item.ShowTitle != "" || p.Item.EpisodeTitle != "" {
					t.Errorf("%s: %+v", kind, p.Item)
				}
			}
			seen[p.Item.Key] = true
		}
		if !seen[episode] || !seen[movie] {
			t.Errorf("%s: schedule without both titles", kind)
		}
	}
	// The movie is on and the episode comes next. These read the saved lineup.
	for moment, want := range map[string]map[string]string{
		"upnext":     {"next.title": "Dance Show", "next.meta": "S1 E3 · Give It Up", "later.title": "A Film"},
		"lowerthird": {"next.title": "Dance Show", "later.title": "A Film", "later.meta": "1h 30m"},
		"back":       {"now.title": "Dance Show", "now.meta": "S1 E3 · Give It Up"},
		"tonight":    {"list[0].title": "Dance Show", "list[0].meta": "S1 E3 · Give It Up", "list[1].title": "A Film", "later.title": "A Film"},
	} {
		bind := s.clipRequest(c, Programme{Start: now, End: now.Add(8 * time.Second), Item: Item{Slate: moment}}).Bind
		for slot, text := range want {
			if bind[slot] != text {
				t.Errorf("%s: %s is %q, want %q", moment, slot, bind[slot], text)
			}
		}
		if bind["later.time"] == "" || bind["later.time"] == bind["next.time"] {
			t.Errorf("%s: later at %q, next at %q", moment, bind["later.time"], bind["next.time"])
		}
	}
	s.mu.Lock()
	s.noteWatchedLocked(c.ID)
	s.mu.Unlock()
	ahead := s.GraphicsRequests(t.Context(), "")
	if len(ahead) == 0 || ahead[0].Moment != "upnext" || ahead[0].Bind["next.title"] != "Dance Show" {
		t.Errorf("graphics made ahead: %+v", ahead)
	}
	for _, it := range []Item{ItemFromTitle(*titles[episode]), personalItem(*titles[episode])} {
		if it.Title != "Dance Show" || it.ShowTitle != "Dance Show" || it.EpisodeTitle != "Give It Up" {
			t.Errorf("new item: %+v", it)
		}
	}
}
