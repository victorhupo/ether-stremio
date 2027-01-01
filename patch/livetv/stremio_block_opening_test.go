package livetv

import (
	"context"
	"errors"
	"reflect"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/braedonsaunders/ether/internal/core"
)

var openingVideo = strings.Repeat("ab", 32)

func openedChannel() Channel {
	return Channel{
		ID: "opened", Name: "Opened", Number: "7", Kind: "virtual", Enabled: true, Mode: "order", Timezone: "UTC",
		Items: []Item{{Key: 1, Title: "Base", DurationMS: 25 * 60_000}},
		Blocks: []Block{
			{ID: "a", Name: "Morning", Start: 480, End: 540, Items: []Item{{Key: 2, Title: "Two", DurationMS: 20 * 60_000}, {Key: 3, Title: "Three", DurationMS: 20 * 60_000}}, Opening: &BlockOpening{Digest: openingVideo, DurationMS: 30_000}},
			{ID: "b", Name: "Plain", Start: 600, End: 660, Items: []Item{{Key: 4, Title: "Four", DurationMS: 20 * 60_000}}},
		},
		clipDuration: testGraphics{}.Duration,
	}
}

func airs(ps []Programme, from, until time.Time) []string {
	out := []string{}
	for _, p := range ps {
		if !p.Start.Before(from) && p.Start.Before(until) {
			out = append(out, p.Start.Format("15:04:05-")+p.End.Format("15:04:05 ")+orText(p.Item.Slate, p.Item.Title))
		}
	}
	return out
}

// An opening airs as its block starts. The titles come right after it, and the
// block ends when it did.
func TestStremioBlockOpeningAirsFirst(t *testing.T) {
	day := time.Date(2026, 11, 2, 0, 0, 0, 0, time.UTC)
	at := func(minute int) time.Time { return day.Add(time.Duration(minute) * time.Minute) }
	half := []Item{{Key: 5, Title: "Half", DurationMS: 30 * 60_000}, {Key: 6, Title: "Hour", DurationMS: 30 * 60_000}}
	pin := func(start, end int) []PinnedSlot {
		return []PinnedSlot{{ID: "p", Name: "Pinned", Start: start, End: end, Items: []Item{{Key: 9, Title: "Pinned", DurationMS: int64(end-start) * 60_000}}}}
	}
	for name, test := range map[string]struct {
		change func(c *Channel)
		want   []string
	}{
		"cut":     {func(c *Channel) {}, []string{"08:00:00-08:00:30 opening", "08:00:30-08:20:30 Two", "08:20:30-08:40:30 Three", "08:40:30-09:00:00 Two"}},
		"none":    {func(c *Channel) { c.Blocks[0].Opening = nil }, []string{"08:00:00-08:20:00 Two", "08:20:00-08:40:00 Three", "08:40:00-09:00:00 Two"}},
		"aligned": {func(c *Channel) { c.Blocks[0].Items, c.Blocks[0].Align = half, "half" }, []string{"08:00:00-08:00:30 opening", "08:00:30-08:30:00 Half", "08:30:00-09:00:00 Hour"}},
		"aligned and padded": {func(c *Channel) {
			c.Blocks[0].Items, c.Blocks[0].Align, c.Blocks[0].Fit = half, "half", "pad"
		}, []string{"08:00:00-08:00:30 opening", "08:00:30-08:30:00 Half", "08:30:00-09:00:00 Hour"}},
		"padded": {func(c *Channel) {
			c.Blocks[0].Sources, c.Blocks[0].Fit = []ProgramSource{{ID: "s", Kind: "items", Items: half}}, "pad"
		}, []string{"08:00:00-08:00:30 opening", "08:00:30-08:30:30 Half", "08:30:30-09:00:00 Hour"}},
		"pinned inside":            {func(c *Channel) { c.Pins = pin(490, 530) }, []string{"08:00:00-08:00:30 opening", "08:00:30-08:10:00 Two", "08:10:00-08:50:00 Pinned", "08:50:00-09:00:00 Two"}},
		"pinned at first":          {func(c *Channel) { c.Pins = pin(480, 530) }, []string{"08:00:00-08:50:00 Pinned", "08:50:00-08:50:30 opening", "08:50:30-09:00:00 Two"}},
		"longer than what is left": {func(c *Channel) { c.Blocks[0].Opening.DurationMS = 60 * 60_000 }, []string{"08:00:00-08:20:00 Two", "08:20:00-08:40:00 Three", "08:40:00-09:00:00 Two"}},
		"no graphics":              {func(c *Channel) { c.clipDuration = nil }, []string{"08:00:00-08:20:00 Two", "08:20:00-08:40:00 Three", "08:40:00-09:00:00 Two"}},
	} {
		t.Run(name, func(t *testing.T) {
			c := openedChannel()
			test.change(&c)
			all := Schedule(c, day, day.AddDate(0, 0, 2))
			if got := airs(all, at(480), at(540)); !slices.Equal(got, test.want) {
				t.Errorf("airs %q\nwant %q", got, test.want)
			}
			if got := airs(all, at(600), at(660)); !slices.Equal(got, []string{"10:00:00-10:20:00 Four", "10:20:00-10:40:00 Four", "10:40:00-11:00:00 Four"}) {
				t.Errorf("the block without an opening airs %q", got)
			}
			narrow := Schedule(c, at(481), at(700))
			if wide := programmeSlice(all, at(481), at(700)); !reflect.DeepEqual(wide, narrow) {
				t.Error("overlapping windows differ")
			}
		})
	}
}

// The guide has the titles one after the other, and the timeline has the opening.
func TestStremioBlockOpeningInTheGuide(t *testing.T) {
	day := time.Date(2026, 11, 2, 0, 0, 0, 0, time.UTC)
	for name, look := range map[string]*ChannelLook{"no style": nil, "gaps": {LookID: "look", UpNext: true}, "insert": {LookID: "look", UpNext: true, Placement: "insert"}} {
		c := openedChannel()
		c.Look = look
		guide := guideSchedule(c, day, day.AddDate(0, 0, 1))
		if len(guide) == 0 || guide[0].Start.After(day) {
			t.Fatalf("%s: the guide starts late", name)
		}
		for i, p := range guide {
			if interstitial(p.Item) {
				t.Errorf("%s: %s is in the guide at %s", name, p.Item.Slate, p.Start)
			}
			if i > 0 && !guide[i-1].End.Equal(p.Start) {
				t.Errorf("%s: nothing in the guide from %s to %s", name, guide[i-1].End, p.Start)
			}
		}
		line := buildTimeline(c, Schedule(c, day, day.AddDate(0, 0, 1)), day.UnixMilli(), day.AddDate(0, 0, 1).UnixMilli(), day)
		at := slices.IndexFunc(line.Elements, func(e TimelineElement) bool { return e.Kind == "opening" })
		if at < 0 {
			t.Fatalf("%s: no opening in the timeline", name)
		}
		if e := line.Elements[at]; e.Title != "Morning" || e.BlockID != "a" || e.Start != day.Add(8*time.Hour).UnixMilli() || e.End-e.Start != 30_000 {
			t.Errorf("%s: the timeline has %+v", name, e)
		}
	}
}

type openingGraphics struct {
	testGraphics
	mu      sync.Mutex
	ensured []core.ClipRequest
}

func (g *openingGraphics) Ensure(_ context.Context, r core.ClipRequest) {
	g.mu.Lock()
	defer g.mu.Unlock()
	g.ensured = append(g.ensured, r)
}

func (g *openingGraphics) VideoLength(_ context.Context, digest string) (time.Duration, error) {
	if digest != openingVideo {
		return 0, errors.New("no such video")
	}
	return 12340 * time.Millisecond, nil
}

// Saving a channel measures its openings and makes their files.
func TestStremioBlockOpeningIsSaved(t *testing.T) {
	graphics := &openingGraphics{}
	s := testService(t, Options{Graphics: graphics})
	c := openedChannel()
	c.clipDuration = nil
	c.Blocks[0].Opening = &BlockOpening{Digest: openingVideo}
	c.Blocks[1].Opening = &BlockOpening{}
	if _, err := s.SaveChannel(t.Context(), c); err != nil {
		t.Fatal(err)
	}
	saved, err := s.Channel(t.Context(), c.ID)
	if err != nil {
		t.Fatal(err)
	}
	if got := saved.Blocks[0].Opening; got == nil || *got != (BlockOpening{openingVideo, 12340}) {
		t.Errorf("saved %+v", got)
	}
	if got := saved.Blocks[1].Opening; got != nil {
		t.Errorf("an empty opening is saved as %+v", got)
	}
	want := s.clipRequest(s.graphicsChannel(saved), Programme{BlockID: "a", Item: Item{Slate: openingSlate}})
	if want.AssetDigest != openingVideo || want.AssetDuration != 12340*time.Millisecond {
		t.Errorf("asks for %+v", want)
	}
	graphics.mu.Lock()
	if !slices.ContainsFunc(graphics.ensured, func(r core.ClipRequest) bool { return reflect.DeepEqual(r, want) }) {
		t.Error("the file isn't made when the channel is saved")
	}
	graphics.mu.Unlock()

	for name, opening := range map[string]BlockOpening{
		"unknown video":         {Digest: strings.Repeat("cd", 32)},
		"not a video":           {Digest: "../video"},
		"as long as its block":  {Digest: openingVideo, DurationMS: 60 * 60_000},
		"not a digest, in size": {Digest: strings.Repeat("xy", 32)},
	} {
		c.Blocks[0].Opening = &opening
		if _, err := s.SaveChannel(t.Context(), c); err == nil {
			t.Errorf("%s: saved", name)
		}
	}
}
