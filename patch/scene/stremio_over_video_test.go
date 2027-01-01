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
		base, above, split := SplitOverVideo(c.doc, 0)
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

// The same cases are in behind-video.test.ts: the editor and the channel must agree.
func TestStremioLayersBehindAKeyedVideo(t *testing.T) {
	full := Layer{ID: "bg", Type: "rect", X: 0.0, Y: 0.0, W: 1920.0, H: 1080.0}
	title := Layer{ID: "title", Type: "text", Text: "{next.title}"}
	with := func(change func(*Layer)) Layer {
		l := full
		change(&l)
		return l
	}
	moves := func(from, to float64) Value {
		return map[string]any{"keys": []any{[]any{0.0, from}, []any{1.0, to}}}
	}
	for _, c := range []struct {
		name   string
		layers []Layer
		count  int
	}{
		{"nothing fills the screen", []Layer{title, full}, 0},
		{"a background", []Layer{full, title}, 1},
		{"a picture over a background", []Layer{full, {ID: "art", Type: "art", Src: "{next.backdrop}"}, title}, 2},
		{"a hidden layer between", []Layer{{ID: "off", Type: "text", Hidden: true}, full, title}, 2},
		{"a slow zoom", []Layer{with(func(l *Layer) { l.Scale = moves(1, 1.2) }), title}, 1},
		{"a picture that slides in", []Layer{with(func(l *Layer) { l.X = moves(1920, 0) }), title}, 0},
		{"a small picture", []Layer{with(func(l *Layer) { l.W = 900.0 }), title}, 0},
		{"a turned picture", []Layer{with(func(l *Layer) { l.Rotate = 0.2 }), title}, 0},
		{"a layer that mixes with the video", []Layer{with(func(l *Layer) { l.Blend = "multiply" }), title}, 0},
		{"a group that fades everything", []Layer{{ID: "all", Type: "group", Layers: []Layer{full, title}}}, 1},
	} {
		doc := overVideoDoc(c.layers...)
		if got := BehindVideo(doc); got != c.count {
			t.Errorf("%s: %d layers behind the video", c.name, got)
			continue
		}
		if c.count == 0 {
			continue
		}
		// What shows through stays in the file with the video, the title does not.
		base, above, split := SplitOverVideo(doc, c.count)
		if !split || len(*sceneLayers(&base)) != c.count || len(*sceneLayers(&above)) != 1 || BehindVideo(base) != c.count {
			t.Errorf("%s: split %v into %d and %d", c.name, split, len(*sceneLayers(&base)), len(*sceneLayers(&above)))
		}
		behind, front := SplitBehind(base, c.count)
		if len(*sceneLayers(&behind)) != c.count || (*sceneLayers(&front))[0].ID != "video-only" {
			t.Errorf("%s: the file has %d layers behind the video", c.name, len(*sceneLayers(&behind)))
		}
	}
	art := Layer{ID: "art", Type: "art", Src: "{next.backdrop}"}
	if base, _, split := SplitOverVideo(overVideoDoc(art), 1); !split || base.Layers[0].ID != "art" {
		t.Error("a scene with only live artwork behind its video does not split")
	}
	if got := LiveSlots([]Layer{art, title, {ID: "a", Type: "text", Text: "{next.title} {words.next}"}}); len(got) != 2 {
		t.Errorf("live slots %q", got)
	}
}
