package livetv

import (
	"context"
	"errors"
	"path"
	"slices"
	"strconv"
	"testing"
	"time"

	"github.com/braedonsaunders/ether/internal/core"
	"github.com/braedonsaunders/ether/internal/onair"
)

// clippingGraphics keeps clips in memory. Files of the broken titles cannot be cut.
type clippingGraphics struct {
	testGraphics
	playback *fakePlayback
	broken   map[core.RatingKey]bool
	clips    map[core.RatingKey]bool
	tried    []core.RatingKey
	open     int // files open when a clip is cut
}

func (g *clippingGraphics) ClipWishes(r core.ClipRequest) []onair.ClipWish {
	if r.Moment != "upnext" {
		return nil
	}
	return []onair.ClipWish{{Slot: "now", Seconds: 4}, {Slot: "next", Seconds: 6}, {Slot: "later", Seconds: 5}}
}

func (g *clippingGraphics) ProgrammeClip(key core.RatingKey, _ int, at time.Time) (string, bool) {
	return "clip-" + strconv.FormatUint(uint64(key), 10), g.clips[key]
}

func (g *clippingGraphics) CutProgrammeClip(_ context.Context, key core.RatingKey, _ int, input string, length time.Duration) error {
	n, err := strconv.Atoi(path.Base(input))
	if err != nil || length != time.Hour {
		return errors.New("not a file of the channel")
	}
	g.playback.mu.Lock()
	file := g.playback.prepared[n-1].Key
	g.open = max(g.open, len(g.playback.prepared)-len(g.playback.stopped))
	g.playback.mu.Unlock()
	g.tried = append(g.tried, file)
	if g.broken[file] {
		return errors.New("broken file")
	}
	g.clips[key] = true
	return nil
}

type seriesCatalog struct {
	*policyCatalog
	children map[core.RatingKey][]core.Title
}

func (c seriesCatalog) Children(_ context.Context, key core.RatingKey) ([]core.Title, error) {
	return c.children[key], nil
}

// The clips are of the programmes that the scene names, made only for a channel
// that somebody watches. An episode without a file shows another of its season,
// and then of its series; a film shows only itself.
func TestStremioProgrammeClipsAreMadeAhead(t *testing.T) {
	now := time.Unix(1_700_000_000, 0).UTC()
	show := core.ShowKey(7)
	episode := func(season, number int) core.RatingKey { return core.EpisodeKey(7, season, number) }
	titles, children := map[core.RatingKey]*core.Title{}, map[core.RatingKey][]core.Title{}
	for season := 1; season <= 2; season++ {
		key := core.SeasonKey(7, season)
		children[show] = append(children[show], core.Title{Key: key, Type: core.TypeSeason, ShowKey: show, Season: season})
		for number := 1; number <= 5; number++ {
			title := core.Title{Key: episode(season, number), Type: core.TypeEpisode, Title: "Episode", ShowKey: show, ShowTitle: "Dance Show", Season: season, Episode: number, Runtime: 20 * time.Minute, PosterPath: "/poster.jpg", BackdropPath: "/back.jpg"}
			titles[title.Key] = &title
			children[key] = append(children[key], title)
		}
	}
	film, second := core.MovieKey(1), core.MovieKey(2)
	for _, key := range []core.RatingKey{film, second} {
		titles[key] = &core.Title{Key: key, Type: core.TypeMovie, Title: "A Film", Runtime: 20 * time.Minute, PosterPath: "/film.jpg"}
	}
	titles[show] = &core.Title{Key: show, Type: core.TypeShow, Title: "Dance Show"}

	playback := &fakePlayback{}
	graphics := &clippingGraphics{playback: playback, clips: map[core.RatingKey]bool{}, broken: map[core.RatingKey]bool{film: true, episode(2, 3): true, episode(2, 2): true, episode(2, 4): true}}
	s := testService(t, Options{
		Catalog: seriesCatalog{&policyCatalog{titles: titles}, children}, Playback: playback, Graphics: graphics, Now: func() time.Time { return now },
		InputUser: func(context.Context) (*core.User, error) { return &core.User{ID: 1}, nil },
	})
	c := testChannel()
	c.Mode, c.Epoch = "order", now.Add(-time.Minute)
	c.Look = &ChannelLook{LookID: "look", UpNext: true, Placement: "insert"}
	c.Items = nil
	for _, key := range []core.RatingKey{second, episode(2, 3), film} {
		c.Items = append(c.Items, ItemFromTitle(*titles[key]))
	}
	c, err := s.SaveChannel(t.Context(), c)
	if err != nil {
		t.Fatal(err)
	}

	s.PrepareProgrammeClips(t.Context())
	if len(playback.prepared) != 0 {
		t.Fatalf("%d files opened with nobody watching", len(playback.prepared))
	}
	s.mu.Lock()
	s.noteWatchedLocked(c.ID)
	s.mu.Unlock()
	s.PrepareProgrammeClips(t.Context())
	slices.Sort(graphics.tried)
	want := []core.RatingKey{second, film, episode(2, 3), episode(2, 2), episode(2, 4), episode(1, 1)}
	slices.Sort(want)
	if !slices.Equal(graphics.tried, want) {
		t.Errorf("files tried: %v, want %v", graphics.tried, want)
	}
	if !graphics.clips[second] || !graphics.clips[episode(2, 3)] || graphics.clips[film] || len(graphics.clips) != 2 {
		t.Errorf("clips made: %v", graphics.clips)
	}
	if graphics.open != 1 || len(playback.stopped) != len(playback.prepared) {
		t.Errorf("%d files open at a time, %d of %d closed", graphics.open, len(playback.stopped), len(playback.prepared))
	}
	for _, ps := range playback.prepared {
		if !core.IsChannelInput(ps.ClientID) {
			t.Errorf("a clip is opened as somebody watching: %q", ps.ClientID)
		}
	}
	// A title without a clip is left alone for a while, and then tried again.
	opened := len(playback.prepared)
	s.PrepareProgrammeClips(t.Context())
	if len(playback.prepared) != opened {
		t.Error("the same file is tried over and over")
	}

	lineup := Schedule(s.graphicsChannel(c), now, now.Add(time.Hour))
	at := slices.IndexFunc(lineup, func(p Programme) bool { return p.Item.Slate == "upnext" })
	if at < 0 {
		t.Fatalf("no scene in %v", lineup)
	}
	card := lineup[at]
	id := func(key core.RatingKey) string { return "clip-" + strconv.FormatUint(uint64(key), 10) }
	r := s.clipRequest(c, card)
	if r.Bind["next.title"] != "Dance Show" || r.Bind["next.clip"] != id(episode(2, 3)) || r.Bind["now.clip"] != id(second) || r.Bind["later.clip"] != "" {
		t.Errorf("the scene shows %v", r.Bind)
	}
	if r.Art["now.poster"] == "" || r.Art["next.backdrop"] == "" || r.Art["later.poster"] == "" {
		t.Errorf("the pictures in the clips' place: %v", r.Art)
	}
	card.Item.Slate = "ident"
	if r := s.clipRequest(c, card); r.Bind["next.clip"] != "" {
		t.Errorf("a scene without clips has one: %v", r.Bind)
	}
}
