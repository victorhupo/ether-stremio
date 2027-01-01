package livetv

import (
	"context"
	"errors"
	"slices"
	"sort"
	"time"

	"github.com/braedonsaunders/ether/internal/core"
	"github.com/braedonsaunders/ether/internal/onair"
)

const (
	clipsAhead = time.Hour // how early a programme's clip is asked for
	clipBudget = 6 * time.Minute
	clipTries  = 4 // files opened for one clip
	// clipAgain is how long a programme without a usable file is left alone.
	clipAgain = 30 * time.Minute
)

// clipGraphics keeps the clips that scenes show of the programmes.
type clipGraphics interface {
	ClipWishes(core.ClipRequest) []onair.ClipWish
	ProgrammeClip(core.RatingKey, int, time.Time) (string, bool)
	CutProgrammeClip(ctx context.Context, key core.RatingKey, seconds int, input string, length time.Duration) error
}

type clipJob struct {
	channel Channel
	item    Item
	seconds int
	start   time.Time // of the scene
}

// bindClips gives r the clips that its scene shows, and the artwork that takes
// the place of one that isn't ready.
func (s *Service) bindClips(r core.ClipRequest, c Channel, p Programme, snapshots ...[]Programme) {
	g, ok := s.o.Graphics.(clipGraphics)
	if !ok {
		return
	}
	for _, w := range g.ClipWishes(r) {
		item, ok := s.clipItem(c, p, w.Slot, snapshots...)
		if !ok {
			continue
		}
		for _, picture := range [][2]string{{"poster", item.Thumb}, {"backdrop", item.Art}} {
			name, kind := w.Slot+"."+picture[0], picture[0]
			if kind == "backdrop" {
				kind = "art"
			}
			if r.Art[name] == "" {
				if ref := ArtworkRef(item.Key, picture[1], kind); ref != "" {
					r.Art[name] = ref
				}
			}
		}
		if id, ready := g.ProgrammeClip(item.Key, w.Seconds, p.Start); ready {
			r.Bind[w.Slot+".clip"] = id
		}
	}
}

// clipItem is the programme that a scene calls now, next or later. After a
// break the programme that goes on is both the one that is on and the next.
func (s *Service) clipItem(c Channel, scene Programme, slot string, snapshots ...[]Programme) (Item, bool) {
	c = s.graphicsChannel(c)
	if scene.Start.IsZero() {
		scene.Start = s.o.Now()
		scene.End = scene.Start
	}
	if slot == "now" && scene.Item.Slate != "back" {
		ps := Schedule(c, scene.Start.Add(-4*time.Hour), scene.Start)
		for i := len(ps) - 1; i >= 0; i-- {
			if ps[i].Item.Key != 0 && ps[i].Start.Before(scene.Start) {
				return ps[i].Item, true
			}
		}
		return Item{}, false
	}
	skip := 0
	if slot == "later" {
		skip = 1
	}
	var upcoming []Programme
	if len(snapshots) > 0 {
		upcoming = snapshots[0]
	}
	for _, ps := range [][]Programme{upcoming, nil} {
		if ps == nil {
			// A short snapshot may end before the programme.
			ps = Schedule(c, scene.Start, scene.End.Add(24*time.Hour))
		}
		left := skip
		for _, p := range ps {
			if p.Item.Key == 0 || p.Start.Before(scene.End) {
				continue
			}
			if left == 0 {
				return p.Item, true
			}
			left--
		}
	}
	return Item{}, false
}

// PrepareProgrammeClips makes the clips that the channels being watched show in
// the next hour, soonest first and one at a time.
func (s *Service) PrepareProgrammeClips(ctx context.Context) {
	if s == nil || s.o.Playback == nil || s.o.InputUser == nil {
		return
	}
	g, ok := s.o.Graphics.(clipGraphics)
	if !ok {
		return
	}
	for ctx.Err() == nil {
		jobs := s.clipJobs(ctx, g)
		if len(jobs) == 0 {
			return
		}
		s.makeClip(ctx, g, jobs[0])
	}
}

// clipJobs lists the clips that are still to be made, soonest first.
func (s *Service) clipJobs(ctx context.Context, g clipGraphics) []clipJob {
	now := s.o.Now()
	var jobs []clipJob
	s.scenesAhead(ctx, clipsAhead, func(c Channel, p Programme, snapshot []Programme) {
		if p.Start.Before(now.Add(onair.ClipLead)) {
			return
		}
		for _, w := range g.ClipWishes(s.cardRequest(c, p, snapshot)) {
			item, ok := s.clipItem(c, p, w.Slot, snapshot)
			if !ok {
				continue
			}
			if until, refused := s.clipsRefused.Load(item.Key); refused && now.Before(until.(time.Time)) {
				continue
			}
			if _, made := g.ProgrammeClip(item.Key, w.Seconds, time.Time{}); !made {
				jobs = append(jobs, clipJob{channel: c, item: item, seconds: w.Seconds, start: p.Start})
			}
		}
	})
	sort.SliceStable(jobs, func(i, j int) bool { return jobs[i].start.Before(jobs[j].start) })
	return jobs
}

// makeClip cuts the clip from the programme itself or, for an episode, from
// another one of its season or its series.
func (s *Service) makeClip(ctx context.Context, g clipGraphics, job clipJob) {
	began := time.Now()
	wait := clipAgain
	err := error(core.ErrNotAvailable)
	defer func() {
		attrs := []any{"channel", job.channel.ID, "programme", job.item.Key, "title", job.item.Title, "seconds", job.seconds, "took", time.Since(began).Round(time.Second)}
		if err == nil {
			s.o.Logger.Info("programme clip is ready", attrs...)
			return
		}
		s.clipsRefused.Store(job.item.Key, s.o.Now().Add(wait))
		s.o.Logger.Info("no programme clip; the scene shows the artwork", append(attrs, "reason", err)...)
	}()
	ctx, cancel := context.WithTimeout(ctx, clipBudget)
	defer cancel()
	user, e := s.o.InputUser(ctx)
	if e != nil {
		err = e
		return
	}
	tries := 0
	for _, item := range s.clipFiles(ctx, job.item) {
		p := Programme{ChannelID: job.channel.ID, Item: item, Start: job.start, End: job.start.Add(time.Duration(item.DurationMS) * time.Millisecond)}
		if s.knownUnavailable(ctx, item.Key) || !s.allowed(ctx, user, job.channel, &p) {
			continue
		}
		if tries++; tries > clipTries || ctx.Err() != nil {
			return
		}
		if err = s.cutClip(ctx, g, user, job, item); err == nil {
			return
		}
		s.o.Logger.Debug("programme clip not cut", "programme", job.item.Key, "from", item.Key, "reason", err)
		if errors.Is(err, core.ErrStreamLimit) {
			wait = 2 * time.Minute // the server is full; it is no fault of the file
			return
		}
	}
}

// clipFiles lists the titles that can stand for a programme: itself and, for an
// episode, two of its season and then others of the series. Earlier episodes
// come first, since they give nothing away.
func (s *Service) clipFiles(ctx context.Context, item Item) []Item {
	files := []Item{item}
	if item.Episode <= 0 || item.ShowKey == 0 || s.o.Catalog == nil {
		return files
	}
	seasons, err := s.o.Catalog.Children(ctx, item.ShowKey)
	if err != nil {
		return files
	}
	seasons = slices.DeleteFunc(slices.Clone(seasons), func(t core.Title) bool { return t.Type != core.TypeSeason || t.Season <= 0 })
	sortNear(seasons, item.Season, func(t core.Title) int { return t.Season })
	for i, season := range seasons {
		if i == 3 {
			break
		}
		episodes, err := s.o.Catalog.Children(ctx, season.Key)
		if err != nil {
			continue
		}
		episodes = slices.DeleteFunc(slices.Clone(episodes), func(t core.Title) bool {
			return t.Type != core.TypeEpisode || t.Episode <= 0 || t.Key == item.Key || s.knownUnavailable(ctx, t.Key)
		})
		near, most := item.Episode, 2
		if season.Season != item.Season {
			near, most = 1, 1
		}
		sortNear(episodes, near, func(t core.Title) int { return t.Episode })
		for _, t := range episodes[:min(most, len(episodes))] {
			other := itemFromTitle(t)
			other.ShowKey = item.ShowKey
			files = append(files, other)
		}
	}
	return files
}

// sortNear puts the nearest number first, and an earlier one before a later.
func sortNear(titles []core.Title, want int, number func(core.Title) int) {
	rank := func(t core.Title) int {
		if d := number(t) - want; d > 0 {
			return 2 * d
		} else {
			return -2*d - 1
		}
	}
	sort.SliceStable(titles, func(i, j int) bool { return rank(titles[i]) < rank(titles[j]) })
}

// cutClip opens item's file as the channel would, and cuts the clip from it.
func (s *Service) cutClip(ctx context.Context, g clipGraphics, user *core.User, job clipJob, item Item) error {
	kbps := firstCopyKbps(false)
	caps := core.ClientCaps{
		ClientID: core.ChannelInputClientID("clip-"+job.channel.ID, item.Key), MaxHeight: 1080,
		MaxBitrateKbps: kbps, BroadcastBitrateKbps: kbps,
		VideoCodecs: []string{"h264"}, AudioCodecs: []string{"aac"},
	}
	open := func() (*core.PlaySession, error) {
		if grouped, ok := s.o.Playback.(core.ChannelPreparer); ok {
			return grouped.PrepareChannel(ctx, user, item.Key, caps, "broadcast-clips-"+job.channel.ID)
		}
		return s.o.Playback.Prepare(ctx, user, item.Key, caps)
	}
	ps, err := open()
	if limit := (*core.ChannelSourceLimitError)(nil); errors.As(err, &limit) && limit.NeedsKbps > 0 {
		// Every copy is larger than a channel opens first; take the smallest.
		caps.BroadcastLastResort = true
		caps.MaxBitrateKbps, caps.BroadcastBitrateKbps = limit.NeedsKbps, limit.NeedsKbps
		ps, err = open()
	}
	if err != nil {
		return err
	}
	defer s.o.Playback.Stop(ps.ID)
	length := ps.Info.Duration
	if length <= 0 {
		length = time.Duration(item.DurationMS) * time.Millisecond
	}
	return g.CutProgrammeClip(ctx, job.item.Key, job.seconds, s.o.Playback.InputURL(ps.ID), length)
}
