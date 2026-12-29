package scene

import "slices"

// Blends reports whether a visible layer mixes its colours with what is behind
// the scene.
func Blends(layers []Layer) bool { return slices.ContainsFunc(layers, LayerBlends) }

// LayerBlends is Blends for one layer and the layers inside it.
func LayerBlends(l Layer) bool {
	return !l.Hidden && (l.Blend != "" && l.Blend != "normal" || Blends(l.Layers))
}

// Procedural reports whether a layer is drawn anew for every picture.
func Procedural(layers []Layer) bool { return slices.ContainsFunc(layers, hasProceduralLayer) }

// SplitOverVideo is SplitSlotLayers for a scene with a video behind it. The
// video is only in the cached base, so the scene must always split: at its
// first layer with live text or that mixes with the video.
func SplitOverVideo(d Document) (base Document, overlay Document, splittable bool) {
	if base, overlay, splittable = SplitSlotLayers(d); splittable && !Blends(base.Layers) {
		return base, overlay, true
	}
	if len(d.Layers) == 0 {
		return d, Document{}, false
	}
	base, overlay = cloneDocument(d), cloneDocument(d)
	below, above := &base.Layers, &overlay.Layers
	if len(base.Layers) == 1 && isPlainEnvelope(base.Layers[0]) {
		below, above = &base.Layers[0].Layers, &overlay.Layers[0].Layers
	}
	first := slices.IndexFunc(*below, func(l Layer) bool {
		return layerHasLiveSlot(l, d.Moment) || LayerBlends(l)
	})
	if first < 0 {
		return d, Document{}, false
	}
	*below = append([]Layer(nil), (*below)[:first]...)
	if first == 0 {
		// The base is the video alone.
		*below = []Layer{{ID: "video-only", Type: "rect", X: 0.0, Y: 0.0, W: 1.0, H: 1.0, Fill: "#000000@0"}}
	}
	*above = append([]Layer(nil), (*above)[first:]...)
	base.Slots, overlay.Slots = nil, nil
	overlay.Audio, overlay.Post = nil, nil
	if base.Validate() != nil || overlay.Validate() != nil {
		return d, Document{}, false
	}
	return base, overlay, true
}
