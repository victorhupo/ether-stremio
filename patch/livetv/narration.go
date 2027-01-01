package livetv

import (
	"context"
	"sort"
	"time"

	"github.com/braedonsaunders/ether/internal/core"
	"github.com/braedonsaunders/ether/internal/onair"
)

// narrationAhead is how early a phrase is asked for. One takes about a minute.
const narrationAhead = time.Hour

// clipRequest is the request for a graphic, with the clips it shows and the
// names its narrator says.
func (s *Service) clipRequest(c Channel, p Programme, snapshots ...[]Programme) core.ClipRequest {
	r := s.cardRequest(c, p, snapshots...)
	s.bindClips(r, c, p, snapshots...)
	if !s.narrated(r) {
		return r
	}
	var next, later string
	if len(snapshots) > 0 {
		next, later = namesAfter(snapshots[0], p.End)
	}
	// A short snapshot may end before the second programme.
	if later == "" {
		next, later = namesAfter(s.withSeriesNames(s.serviceContext(), Schedule(s.graphicsChannel(c), p.Start, p.End.Add(24*time.Hour))), p.End)
	}
	onair.BindNarration(r, s.nameBefore(c, p, next), next, later)
	return r
}

// nameBefore gives the programme that was on before a scene. Back from a break,
// it is the one that goes on.
func (s *Service) nameBefore(c Channel, p Programme, next string) string {
	if p.Item.Slate == "back" {
		return next
	}
	item, ok := s.clipItem(c, p, "now")
	if !ok {
		return ""
	}
	return s.withSeriesNames(s.serviceContext(), []Programme{{Item: item}})[0].Item.Title
}

func (s *Service) narrated(r core.ClipRequest) bool {
	g, ok := s.o.Graphics.(interface{ Narrated(core.ClipRequest) bool })
	return ok && g.Narrated(r)
}

// namesAfter gives the programme that starts when a scene ends, and the one
// after it. The rest of a programme cut by breaks is still the same programme.
func namesAfter(ps []Programme, end time.Time) (next, later string) {
	var first core.RatingKey
	for _, p := range ps {
		if p.Item.Key == 0 || p.Start.Before(end) {
			continue
		}
		if first == 0 {
			first, next = p.Item.Key, p.Item.Title
			continue
		}
		if p.Item.Key == first && p.sourceOffset > 0 {
			continue
		}
		return next, p.Item.Title
	}
	return next, ""
}

// NarrationRequests lists the scenes with a voice that each channel being
// watched shows in the next hour, soonest first.
func (s *Service) NarrationRequests(ctx context.Context) []core.ClipRequest {
	var out []core.ClipRequest
	s.scenesAhead(ctx, narrationAhead, func(c Channel, p Programme, snapshot []Programme) {
		if r := s.clipRequest(c, p, snapshot); s.narrated(r) {
			r.Boundary = p.Start
			out = append(out, r)
		}
	})
	sort.SliceStable(out, func(i, j int) bool { return out[i].Boundary.Before(out[j].Boundary) })
	return out
}

// scenesAhead visits the full-screen scenes that start soon on the channels
// being watched.
func (s *Service) scenesAhead(ctx context.Context, ahead time.Duration, visit func(c Channel, p Programme, snapshot []Programme)) {
	active := s.activeWatchedChannels()
	if len(active) == 0 {
		return
	}
	cs, err := s.virtualChannels(ctx)
	if err != nil {
		return
	}
	now := s.o.Now()
	for _, c := range cs {
		if !c.Enabled || !active[c.ID] {
			continue
		}
		c = s.graphicsChannel(c)
		snapshot := s.withSeriesNames(ctx, Schedule(c, now, now.Add(ahead+24*time.Hour)))
		for _, p := range snapshot {
			if p.Start.After(now.Add(ahead)) {
				break
			}
			if !p.Start.After(now) || p.Item.ReelClipID != "" || (!interstitial(p.Item) && p.Item.Slate != offAirSlate) {
				continue
			}
			visit(c, p, snapshot)
		}
	}
}
