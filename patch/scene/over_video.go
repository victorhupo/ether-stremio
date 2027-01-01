package scene

import (
	"encoding/json"
	"regexp"
	"slices"
)

// Blends reports whether a visible layer mixes its colours with what is behind
// the scene.
func Blends(layers []Layer) bool { return slices.ContainsFunc(layers, LayerBlends) }

// LayerBlends is Blends for one layer and the layers inside it.
func LayerBlends(l Layer) bool {
	return !l.Hidden && (l.Blend != "" && l.Blend != "normal" || Blends(l.Layers))
}

// Procedural reports whether a layer is drawn anew for every picture.
func Procedural(layers []Layer) bool { return slices.ContainsFunc(layers, hasProceduralLayer) }

var slotPattern = regexp.MustCompile(`\{([^{}"]+)\}`)

// LiveSlots names what the layers show of the programme, the schedule or the viewer.
func LiveSlots(layers []Layer) []string {
	raw, _ := json.Marshal(layers)
	var slots []string
	for _, found := range slotPattern.FindAllSubmatch(raw, -1) {
		if slot := string(found[1]); IsLiveSlotKey(slot) && !slices.Contains(slots, slot) {
			slots = append(slots, slot)
		}
	}
	return slots
}

// nothing stands for a part of a scene without layers.
func nothing() []Layer {
	return []Layer{{ID: "video-only", Type: "rect", X: 0.0, Y: 0.0, W: 1.0, H: 1.0, Fill: "#000000@0"}}
}

// sceneLayers are the scene's layers, inside the group that fades them all if
// there is one.
func sceneLayers(d *Document) *[]Layer {
	if len(d.Layers) == 1 {
		group := d.Layers[0]
		group.Layers = make([]Layer, 2) // any number of layers will do here
		if isPlainEnvelope(group) {
			return &d.Layers[0].Layers
		}
	}
	return &d.Layers
}

// extent returns the smallest and largest number that v has over time.
func extent(v Value, fallback float64) (low, high float64, ok bool) {
	switch x := v.(type) {
	case nil:
		return fallback, fallback, true
	case float64:
		return x, x, true
	case int:
		return float64(x), float64(x), true
	case map[string]any:
		keys, _ := x["keys"].([]any)
		for i, key := range keys {
			step, _ := key.([]any)
			if len(step) < 2 {
				return 0, 0, false
			}
			n, isNumber := step[1].(float64)
			if !isNumber {
				return 0, 0, false
			}
			if i == 0 {
				low, high = n, n
			}
			low, high = min(low, n), max(high, n)
		}
		return low, high, len(keys) > 0
	}
	return 0, 0, false
}

// fillsScreen reports whether a layer covers the whole screen all the time it
// is shown. behind-video.ts does the same.
func fillsScreen(l Layer) bool {
	if !slices.Contains([]string{"rect", "image", "art", "noise"}, l.Type) || l.Clip != "" || LayerBlends(l) {
		return false
	}
	const slack = 8
	if low, high, ok := extent(l.Rotate, 0); !ok || low != 0 || high != 0 {
		return false
	}
	scale, _, ok := extent(l.Scale, 1)
	for _, side := range []struct {
		at, size, scale Value
		whole           float64
	}{{l.X, l.W, l.ScaleX, 1920}, {l.Y, l.H, l.ScaleY, 1080}} {
		from, latest, okAt := extent(side.at, 0)
		size, _, okSize := extent(side.size, side.whole)
		own, _, okScale := extent(side.scale, 1)
		if !ok || !okAt || !okSize || !okScale || latest > slack || from+size*scale*own < side.whole-slack {
			return false
		}
	}
	return true
}

// BehindVideo counts the layers at the bottom of the scene that fill the
// screen. Where the scene's video is transparent, they show through.
func BehindVideo(d Document) int {
	count := 0
	for i, l := range *sceneLayers(&d) {
		if l.Hidden {
			continue
		}
		if !fillsScreen(l) {
			break
		}
		count = i + 1
	}
	return count
}

// SplitBehind separates the first count layers from the ones over them.
func SplitBehind(d Document, count int) (behind, front Document) {
	behind, front = cloneDocument(d), cloneDocument(d)
	behind.Post = nil
	below, above := sceneLayers(&behind), sceneLayers(&front)
	*below, *above = (*below)[:count], (*above)[count:]
	for _, layers := range []*[]Layer{below, above} {
		if len(*layers) == 0 {
			*layers = nothing()
		}
	}
	return behind, front
}

// SplitOverVideo is SplitSlotLayers for a scene with a video behind it. The
// video is only in the cached base, so the scene must always split: at its
// first layer with live text or that mixes with the video. The first behind
// layers are behind the video, so they stay in the base with what they show.
func SplitOverVideo(d Document, behind int) (base Document, overlay Document, splittable bool) {
	if behind == 0 {
		if base, overlay, splittable = SplitSlotLayers(d); splittable && !Blends(base.Layers) {
			return base, overlay, true
		}
	}
	return splitFrom(d, behind, func(l Layer) bool { return layerHasLiveSlot(l, d.Moment) || LayerBlends(l) })
}

// splitFrom splits a scene at its first layer that is drawn live. The first
// behind layers are never.
func splitFrom(d Document, behind int, live func(Layer) bool) (base Document, overlay Document, splittable bool) {
	if len(d.Layers) == 0 {
		return d, Document{}, false
	}
	base, overlay = cloneDocument(d), cloneDocument(d)
	below, above := sceneLayers(&base), sceneLayers(&overlay)
	first := slices.IndexFunc((*below)[behind:], live)
	if first >= 0 {
		first += behind
	} else if first = len(*below); behind == 0 {
		return d, Document{}, false
	}
	*below = append([]Layer(nil), (*below)[:first]...)
	if first == 0 {
		// The base is the video alone.
		*below = nothing()
	}
	*above = append([]Layer(nil), (*above)[first:]...)
	if len(*above) == 0 {
		*above = nothing()
	}
	base.Slots, overlay.Slots = nil, nil
	overlay.Audio, overlay.Post = nil, nil
	if base.Validate() != nil || overlay.Validate() != nil {
		return d, Document{}, false
	}
	return base, overlay, true
}
