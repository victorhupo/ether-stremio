package scene

// NarrationType is a layer that is heard, not seen: a cloned voice. It is in
// the document for its place and its room in the timeline, and no renderer
// draws it.
const NarrationType = "narration"

// Narration is a phrase and how a cloned voice says it.
type Narration struct {
	// Text may have the same names as a text layer: {now.title}, {next.title},
	// {later.title} and {channel.name}.
	Text      string  `json:"text"`
	VoiceID   string  `json:"voiceId"`
	Mood      string  `json:"mood"`
	Intensity string  `json:"intensity"` // light, normal or strong
	Duck      float64 `json:"duck"`      // volume of the scene's sound meanwhile, 0 to 1
	Seed      int     `json:"seed"`      // another number is another take
}

// NarrationLayer is a phrase with the seconds of the scene it is said in.
type NarrationLayer struct {
	Narration
	From, To float64
	// Open tells that the layer goes on to the end of the scene.
	Open bool
}

// NarrationLayers returns the scene's phrases, also the ones in groups. Hidden
// layers are silent.
func NarrationLayers(d Document) []NarrationLayer {
	var found []NarrationLayer
	var visit func(layers []Layer, from, to float64, open bool)
	visit = func(layers []Layer, from, to float64, open bool) {
		for _, l := range layers {
			from, to, open := max(from, l.Start), to, open
			if l.End > 0 {
				to, open = min(to, l.End), open && l.End >= d.Duration
			}
			if l.Hidden || to <= from {
				continue
			}
			if l.Type == NarrationType && l.Narration != nil {
				found = append(found, NarrationLayer{Narration: *l.Narration, From: from, To: to, Open: open})
			}
			visit(l.Layers, from, to, open)
		}
	}
	visit(d.Layers, 0, d.Duration, true)
	return found
}

// WithoutNarration returns the layers that are drawn. They are the same ones
// when there is no voice among them.
func WithoutNarration(layers []Layer) []Layer {
	if !hasNarration(layers) {
		return layers
	}
	drawn := make([]Layer, 0, len(layers))
	for _, l := range layers {
		if l.Type != NarrationType {
			l.Layers = WithoutNarration(l.Layers)
			drawn = append(drawn, l)
		}
	}
	return drawn
}

func hasNarration(layers []Layer) bool {
	for _, l := range layers {
		if l.Type == NarrationType || hasNarration(l.Layers) {
			return true
		}
	}
	return false
}
