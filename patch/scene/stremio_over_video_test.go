package scene

import "testing"

func overVideoDoc(layers ...Layer) Document {
	return Document{V: 1, Moment: "upnext", Duration: 8, Poster: 4, Layers: layers}
}

// A scene over a video splits wherever its live or mixing layers are, so that
// the video stays in the cached base.
func TestStremioScenesOverVideoSplit(t *testing.T) {
	plate := Layer{ID: "plate", Type: "rect", Fill: "#101010"}
	title := Layer{ID: "title", Type: "text", Text: "{next.title}"}
	mixed := Layer{ID: "mixed", Type: "text", Text: "NEXT", Blend: "overlay"}
	hidden := Layer{ID: "hidden", Type: "text", Text: "NEXT", Blend: "overlay", Hidden: true}
	group := func(ls ...Layer) Layer { return Layer{ID: "all", Type: "group", Layers: ls} }
	for name, c := range map[string]struct {
		doc         Document
		base, above int
		split       bool
	}{
		"only live text":          {overVideoDoc(title), 1, 1, true},
		"mixing text":             {overVideoDoc(plate, mixed), 1, 1, true},
		"mixing below live text":  {overVideoDoc(plate, mixed, title), 1, 2, true},
		"live text as before":     {overVideoDoc(plate, title), 1, 1, true},
		"nothing live or mixing":  {overVideoDoc(plate, hidden), 0, 0, false},
		"inside a group for fade": {overVideoDoc(group(plate, mixed, title)), 1, 2, true},
	} {
		base, above, split := SplitOverVideo(c.doc)
		if split != c.split {
			t.Errorf("%s: split %v", name, split)
			continue
		}
		if !split {
			continue
		}
		below, over := base.Layers, above.Layers
		if below[0].Type == "group" {
			below, over = below[0].Layers, over[0].Layers
		}
		if len(below) != c.base || len(over) != c.above {
			t.Errorf("%s: %d layers below and %d above", name, len(below), len(over))
		}
		if HasLiveSlots(base) || Blends(base.Layers) {
			t.Errorf("%s: the base is not reusable", name)
		}
	}
}
