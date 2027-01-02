package livetv

import (
	"time"

	"github.com/braedonsaunders/ether/internal/core"
)

// laterProgramme finds the programme after the next one in the channel's own
// schedule. On air, the one a scene gets ends minutes after it.
func (s *Service) laterProgramme(c Channel, scene Programme) (Programme, bool) {
	from := scene.Start
	if scene.End.Before(from) {
		from = scene.End
	}
	for _, ahead := range []time.Duration{4 * time.Hour, 24 * time.Hour} {
		following := 0
		for _, p := range Schedule(c, from, scene.End.Add(ahead)) {
			if p.Item.Key == 0 || p.Start.Before(scene.End) {
				continue
			}
			if following++; following == 2 {
				return s.withSeriesNames(s.serviceContext(), []Programme{p})[0], true
			}
		}
	}
	return Programme{}, false
}

// bindLater gives a scene the programme after the next one.
func bindLater(r core.ClipRequest, p Programme, at string) {
	r.Bind["later.title"] = p.Item.Title
	r.Bind["later.time"] = at
	r.Bind["later.meta"] = ProgrammeMeta(p.Item)
	r.Bind["later.logline"] = Logline(p.Item.Summary)
	if ref := ArtworkRef(p.Item.Key, p.Item.Thumb, "poster"); ref != "" {
		r.Art["later.poster"] = ref
	}
	if ref := ArtworkRef(p.Item.Key, p.Item.Art, "art"); ref != "" {
		r.Art["later.backdrop"] = ref
	}
}
