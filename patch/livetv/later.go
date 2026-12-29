package livetv

import "github.com/braedonsaunders/ether/internal/core"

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
