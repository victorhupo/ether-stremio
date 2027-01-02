package onair

import (
	"math"

	"github.com/braedonsaunders/ether/internal/core"
	"github.com/braedonsaunders/ether/internal/onair/scene"
)

// timelineOf returns the seconds of a scene that keeps its own times while the
// channel opens too: one with a video or a voice, which its texts go with. Any
// other scene gives 0, and its title is held still there.
func (s *Service) timelineOf(r core.ClipRequest) float64 {
	if s == nil || r.AssetDigest != "" || r.ReelClipID != "" || !narratedRole(r.Moment) {
		return 0
	}
	sc, ok := s.sceneFor(r)
	if !ok || sc.Video != nil && sc.Video.Mode != "background" {
		return 0
	}
	if sc.Video == nil && len(scene.VideoLayers(sc.Document)) == 0 && len(scene.NarrationLayers(sc.Document)) == 0 {
		return 0
	}
	if sc.Document.Duration <= 0 {
		return 8
	}
	return sc.Document.Duration
}

// restart takes the texts back to the beginning as the scene's video takes over
// from the still picture. On air, a voice that has begun is not heard again.
func (m *MomentStream) restart() {
	if m.timeline <= 0 {
		return
	}
	m.tick = 0
	if m.voice != nil && (m.replays || !m.voice.begun()) {
		m.voice.at = 0
	}
}

// replay says the phrases again each time a scene that fills a wait starts over.
func (m *MomentStream) replay() {
	if !m.replays || m.voice == nil {
		return
	}
	pass := int64(math.Round(m.timeline * float64(m.fpsNum) / float64(m.fpsDen)))
	if pass > 0 && m.tick%pass == 0 {
		m.voice.at = 0
	}
}

// silent reports that no voice goes with the picture: a title held still may
// last any time.
func (m *MomentStream) silent() bool {
	return m.voice == nil || m.settledTitle || m.replays && m.mode == "static-plate"
}

func (v *voiceOver) begun() bool {
	for _, l := range v.lines {
		if v.at > l.start {
			return true
		}
	}
	return false
}
