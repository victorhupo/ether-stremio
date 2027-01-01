package scene

import "math"

// VideoFile is what a video layer does with its file.
type VideoFile struct {
	Offset      float64 `json:"offset,omitempty"` // seconds of the file to skip
	Sound       bool    `json:"sound,omitempty"`
	KeyGreen    bool    `json:"keyGreen,omitempty"` // a colour of the video is transparent
	KeyColor    string  `json:"keyColor,omitempty"`
	KeyStrength int     `json:"keyStrength,omitempty"`
	Reserve     string  `json:"reserve,omitempty"` // poster or backdrop: what a programme's clip gives way to first
}

// VideoLayer is a layer that shows a video, with the seconds of the scene that
// it is shown and the largest it gets, in the scene's 1920 by 1080 points.
type VideoLayer struct {
	Layer
	From, To      float64
	Width, Height float64
}

// VideoLayers returns the scene's visible video layers, also the ones in groups.
func VideoLayers(d Document) []VideoLayer {
	var found []VideoLayer
	var visit func(layers []Layer, from, to, scale float64)
	visit = func(layers []Layer, from, to, scale float64) {
		for _, l := range layers {
			if l.Hidden {
				continue
			}
			from, to := max(from, l.Start), to
			if l.End > 0 {
				to = min(to, l.End)
			}
			if to <= from {
				continue
			}
			scale := scale * largest(l.Scale, 1) * max(largest(l.ScaleX, 1), largest(l.ScaleY, 1))
			if l.Type == "video" {
				found = append(found, VideoLayer{Layer: l, From: from, To: to, Width: scale * largest(l.W, 1920), Height: scale * largest(l.H, 1080)})
			}
			visit(l.Layers, from, to, scale)
		}
	}
	visit(d.Layers, 0, d.Duration, 1)
	return found
}

func largest(v Value, fallback float64) float64 {
	low, high, ok := extent(v, fallback)
	if !ok {
		return fallback
	}
	return max(math.Abs(low), math.Abs(high))
}

// ThroughVideos counts the scene's layers up to the last one with a video. They
// have to be in the scene's file, with what they show of the programme: a
// video is not drawn while the scene is on air.
func ThroughVideos(d Document) int {
	count := 0
	for i, l := range *sceneLayers(&d) {
		if len(VideoLayers(Document{Duration: d.Duration, Layers: []Layer{l}})) > 0 {
			count = i + 1
		}
	}
	return count
}

// SplitAt is SplitSlotLayers for a scene whose first count layers have to be in
// its file.
func SplitAt(d Document, count int) (base Document, overlay Document, splittable bool) {
	return splitFrom(d, count, func(l Layer) bool { return layerHasLiveSlot(l, d.Moment) })
}
