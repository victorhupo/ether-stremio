package onair

import (
	"bytes"
	"encoding/binary"
	"testing"

	"github.com/braedonsaunders/ether/internal/core"
	"github.com/braedonsaunders/ether/internal/onair/raster"
	"github.com/braedonsaunders/ether/internal/onair/scene"
)

// While the channel opens, a scene with a video or a voice shows and says each
// thing at its time, and all of it again if the wait is longer than the scene.
func TestStremioSceneKeepsItsTimesWhileOpening(t *testing.T) {
	const w, h, tick = 64, 36, voiceRate / 30
	doc := scene.Document{V: 1, Moment: "upnext", Duration: 4, Poster: 1.5, Layers: []scene.Layer{
		{ID: "next", Type: "rect", X: 0.0, Y: 0.0, W: 900.0, H: 1080.0, Fill: "#ffffff", Start: 1, End: 2},
		{ID: "later", Type: "rect", X: 1000.0, Y: 0.0, W: 920.0, H: 1080.0, Fill: "#ffffff", Start: 2, End: 3},
	}}
	plain := func(light byte) *plateReader {
		return &plateReader{pixels: bytes.Repeat([]byte{light}, w*h*3/2), audio: make([]byte, tick*4), remaining: -1}
	}
	said := make([]byte, voiceRate/5*4)
	for i := 0; i < len(said); i += 2 {
		binary.LittleEndian.PutUint16(said[i:], 8000)
	}
	stream := func(timeline float64) *MomentStream {
		return &MomentStream{
			mode: "split-cached", loop: true, width: w, height: h, fpsNum: 30, fpsDen: 1, baseReader: plain(32),
			overlayDoc: &doc, overlayBnd: raster.Bindings{}, timeline: timeline, voice: newVoiceOver(newVoiceLine(said, 1, .3)),
		}
	}
	type moment struct{ next, later, voice bool }
	read := func(m *MomentStream, ticks int) []moment {
		t.Helper()
		var out []moment
		video := make([]byte, w*h*3/2)
		for range ticks {
			audio, err := m.ReadFrame(video)
			if err != nil {
				t.Fatal(err)
			}
			out = append(out, moment{video[h/2*w+w/4] > 150, video[h/2*w+w*3/4] > 150, sampleAt(audio, tick/2) > 4000})
		}
		return out
	}
	check := func(name string, got []moment, from int, want map[int]moment) {
		t.Helper()
		for at, v := range want {
			if got[from+at] != v {
				t.Errorf("%s, tick %d: %+v, want %+v", name, at, got[from+at], v)
			}
		}
	}
	scene4s := map[int]moment{15: {}, 32: {next: true, voice: true}, 45: {next: true}, 75: {later: true}, 105: {}}

	m := stream(4)
	m.StartCompleteTitle()
	got := read(m, 240)
	check("the first time", got, 0, scene4s)
	check("again", got, 120, scene4s)

	// The same scene from the still picture on, once its video is ready.
	m = stream(4)
	m.mode, m.baseReader, m.externalSegmentClock = "static-plate", plain(32), true
	ready := false
	m.promote = func() FrameReader {
		if !ready {
			return nil
		}
		return plain(32)
	}
	m.StartCompleteTitle()
	for at, v := range read(m, 50) {
		if v != (moment{}) {
			t.Fatalf("still picture, tick %d: %+v", at, v)
		}
	}
	ready = true
	check("after the still picture", read(m, 120), 0, scene4s)

	// A scene without them has its title from the start and no voice.
	m = stream(0)
	m.StartCompleteTitle()
	for at, v := range read(m, 120) {
		if v != (moment{next: true}) {
			t.Fatalf("held title, tick %d: %+v", at, v)
		}
	}

	s := testService(t, Options{})
	look := cloneSeededLook(t, s, "own-times", "Own times")
	r := core.ClipRequest{LookID: look.ID, Moment: "upnext", ChannelID: "c", Bind: map[string]string{}, Art: map[string]string{}}
	if v := s.timelineOf(r); v != 0 {
		t.Errorf("a style's own scene lasts %v", v)
	}
	for name, layer := range map[string]scene.Layer{
		"video": {ID: "extra", Type: "video", Src: "x", Video: &scene.VideoFile{}},
		"voice": {ID: "extra", Type: scene.NarrationType, Narration: &scene.Narration{Text: "Oi."}},
	} {
		changed := look
		changed.Scenes = append([]StyleScene{}, look.Scenes...)
		for i := range changed.Scenes {
			if changed.Scenes[i].Role == "upnext" {
				d := changed.Scenes[i].Document
				d.Duration, d.Layers = 10, append(append([]scene.Layer{}, d.Layers...), layer)
				changed.Scenes[i].Document = d
			}
		}
		s.mu.Lock()
		s.looks[look.ID] = changed
		s.mu.Unlock()
		if v := s.timelineOf(r); v != 10 {
			t.Errorf("a scene with a %s lasts %v", name, v)
		}
	}
}
