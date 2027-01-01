package onair

import (
	"context"
	"encoding/binary"
	"fmt"
	"math"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/braedonsaunders/ether/internal/core"
	"github.com/braedonsaunders/ether/internal/onair/scene"
)

const (
	narrationNow     = "narration.now"
	narrationNext    = "narration.next"
	narrationLater   = "narration.later"
	maxNarrationText = 300
	maxNarrations    = 8 // in a scene
	maxNarrationSeed = 1 << 30
)

var narrationMoods = map[string]bool{
	"neutral": true, "joy": true, "sad": true, "ang": true, "fear": true, "surprise": true, "disgust": true,
	"awe": true, "nostalgia": true, "contempt": true, "disapproval": true, "remorse": true, "outrage": true, "despair": true,
}

var narrationIntensities = map[string]bool{"light": true, "normal": true, "strong": true}

// narratedRole tells the full-screen scenes, where nobody else is speaking,
// from the ones drawn over a programme.
func narratedRole(role string) bool {
	return role != "bug" && role != "lowerthird" && role != "standby" && !strings.HasPrefix(role, "plugin:") && !strings.HasPrefix(role, "screen.")
}

// A narration layer is a phrase a cloned voice says while a full-screen scene is
// on, where the timeline puts it. The names in it are filled for each airing, so
// the voice is made minutes ahead and mixed in on air; it is never part of the
// scene's saved movie.
func validNarration(n *scene.Narration) bool {
	return utf8.RuneCountInString(n.Text) <= maxNarrationText && narrationMoods[n.Mood] && narrationIntensities[n.Intensity] &&
		n.Duck >= 0 && n.Duck <= 1 && n.Seed >= 0 && n.Seed <= maxNarrationSeed
}

func validateNarrations(sc StyleScene, where string) error {
	count := 0
	var check func([]scene.Layer) error
	check = func(layers []scene.Layer) error {
		for _, l := range layers {
			if err := check(l.Layers); err != nil {
				return err
			}
			if l.Type != scene.NarrationType {
				continue
			}
			if count++; count > maxNarrations {
				return fmt.Errorf("%s: use at most %d narrations", where, maxNarrations)
			}
			if sc.Role == "lowerthird" || sc.Role == "bug" {
				return fmt.Errorf("%s: the narrator speaks only in full-screen scenes", where)
			}
			if l.Narration == nil || !validNarration(l.Narration) {
				return fmt.Errorf("%s, layer %q: check the narration's text, mood and volume", where, l.ID)
			}
		}
		return nil
	}
	return check(sc.Document.Layers)
}

// repairNarrationLayer keeps a drafted or imported narration usable, and tells
// whether the layer is worth keeping.
func repairNarrationLayer(layer map[string]any) bool {
	n, ok := layer["narration"].(map[string]any)
	if layer["type"] != scene.NarrationType {
		delete(layer, "narration")
		return true
	}
	if !ok {
		return false
	}
	text := []rune(strings.TrimSpace(strOr(n["text"], "")))
	if len(text) > maxNarrationText {
		text = text[:maxNarrationText]
	}
	mood, intensity := strOr(n["mood"], ""), strOr(n["intensity"], "")
	if !narrationMoods[mood] {
		mood = "neutral"
	}
	if !narrationIntensities[intensity] {
		intensity = "normal"
	}
	within := func(v any, fallback, limit float64) float64 {
		f := numOr(v, fallback)
		if math.IsNaN(f) {
			f = fallback
		}
		return max(0, min(limit, f))
	}
	layer["narration"] = map[string]any{
		"text": string(text), "voiceId": strOr(n["voiceId"], ""), "mood": mood, "intensity": intensity,
		"duck": within(n["duck"], .3, 1), "seed": int(within(n["seed"], 42, maxNarrationSeed)),
	}
	return true
}

// sceneNarration is how styles first kept a narration: one for the whole scene,
// from a second on.
type sceneNarration struct {
	scene.Narration
	At float64 `json:"at"`
}

// layerFor makes it a layer that says the same at the same time.
func (n *sceneNarration) layerFor(sc StyleScene) []scene.Layer {
	layers := sc.Document.Layers
	if n == nil || sc.Role == "lowerthird" || sc.Role == "bug" {
		return layers
	}
	used := map[string]bool{}
	var visit func([]scene.Layer)
	visit = func(ls []scene.Layer) {
		for _, l := range ls {
			used[l.ID] = true
			visit(l.Layers)
		}
	}
	visit(layers)
	id := scene.NarrationType
	for i := 1; used[id]; i++ {
		id = fmt.Sprintf("%s-%d", scene.NarrationType, i)
	}
	voice := n.Narration
	start := max(0, n.At)
	if start >= sc.Document.Duration {
		start = 0
	}
	return append(layers[:len(layers):len(layers)], scene.Layer{ID: id, Type: scene.NarrationType, Start: start, Narration: &voice})
}

// narrationName tells the names bound only for the voice, which no scene draws.
func narrationName(key string) bool {
	return key == narrationNow || key == narrationNext || key == narrationLater
}

// narrationNames are the programmes around a scene: the one before it, the one
// that starts after it and the one after that.
type narrationNames struct {
	Now   string `json:"now"`
	Next  string `json:"next"`
	Later string `json:"later"`
}

// standardNames reads phrases saved with the first names the narrator had,
// where {now} was the programme that starts after the scene.
var standardNames = strings.NewReplacer("{now}", "{next.title}", "{next}", "{later.title}", "{channel}", "{channel.name}")

// phrase fills the names in. A sentence whose name is not known is left out,
// and so is "then, X" when X is what comes next.
func (around narrationNames) phrase(text, channel string) string {
	const next, later = "{next.title}", "{later.title}"
	names := map[string]string{"{now.title}": around.Now, next: around.Next, later: around.Later, "{channel.name}": channel}
	for token, name := range names {
		names[token] = strings.TrimSpace(name)
	}
	var kept []string
	for _, sentence := range sentences(standardNames.Replace(text)) {
		known := true
		for token, name := range names {
			known = known && (name != "" || !strings.Contains(sentence, token))
		}
		if known {
			kept = append(kept, sentence)
		}
	}
	if names[next] == names[later] {
		var once []string
		for _, sentence := range kept {
			if !strings.Contains(sentence, later) || strings.Contains(sentence, next) {
				once = append(once, sentence)
			}
		}
		if len(once) > 0 {
			kept = once
		}
	}
	var filled []string
	for token, name := range names {
		filled = append(filled, token, name)
	}
	return strings.NewReplacer(filled...).Replace(strings.Join(kept, " "))
}

// sentences splits at . ! ? and … followed by a space, and at line breaks.
func sentences(text string) []string {
	var out []string
	var b strings.Builder
	end := func() {
		if s := strings.Join(strings.Fields(b.String()), " "); s != "" {
			out = append(out, s)
		}
		b.Reset()
	}
	rs := []rune(text)
	for i, c := range rs {
		b.WriteRune(c)
		if c == '\n' || (strings.ContainsRune(".!?…", c) && (i+1 == len(rs) || unicode.IsSpace(rs[i+1]))) {
			end()
		}
	}
	end()
	return out
}

// sceneFor picks the scene r will show, as planRaw does.
func (s *Service) sceneFor(r core.ClipRequest) (StyleScene, bool) {
	s.mu.Lock()
	l, ok := s.looks[r.LookID]
	s.mu.Unlock()
	if !ok {
		return StyleScene{}, false
	}
	sc, ok := pickScene(l, r)
	if !ok {
		for _, fallback := range momentFallbacks[r.Moment] {
			pick := r
			pick.Moment = fallback
			if sc, ok = pickScene(l, pick); ok {
				break
			}
		}
	}
	return sc, ok
}

// narrations returns the phrases of the scene that r will show, and whether the
// scene repeats.
func (s *Service) narrations(r core.ClipRequest) (found []scene.NarrationLayer, loops bool) {
	if s == nil || !s.narrator.configured() || r.AssetDigest != "" || r.ReelClipID != "" || !narratedRole(r.Moment) {
		return nil, false
	}
	sc, ok := s.sceneFor(r)
	if !ok {
		return nil, false
	}
	for _, n := range scene.NarrationLayers(sc.Document) {
		if strings.TrimSpace(n.Text) != "" {
			found = append(found, n)
		}
	}
	return found, assetLoop(r.Moment)
}

// Narrated tells the channel whether r's scene has a voice, which needs the
// names of the programmes around it.
func (s *Service) Narrated(r core.ClipRequest) bool {
	found, _ := s.narrations(r)
	return len(found) > 0
}

// BindNarration gives r the names its phrases may say.
func BindNarration(r core.ClipRequest, now, next, later string) {
	r.Bind[narrationNow], r.Bind[narrationNext], r.Bind[narrationLater] = now, next, later
}

// sceneSpeech is what one narration of a scene says, and its place there.
type sceneSpeech struct {
	speech
	at, room float64 // in seconds; a room of 0 has no end
	duck     float64
}

func (s *Service) speechesFor(r core.ClipRequest) []sceneSpeech {
	found, loops := s.narrations(r)
	names := narrationNames{r.Bind[narrationNow], r.Bind[narrationNext], r.Bind[narrationLater]}
	var out []sceneSpeech
	for _, n := range found {
		sp, err := s.narrator.speech(names.phrase(n.Text, r.Bind["channel.name"]), n.Narration)
		if err != nil {
			continue
		}
		said := sceneSpeech{speech: sp, at: n.From, room: n.To - n.From, duck: n.Duck}
		if loops && n.Open {
			said.room = 0
		}
		out = append(out, said)
	}
	return out
}

// OpenMoment opens the scene and, with the phrases that are ready, the voice
// over it. One that isn't ready in time is left out: the scene never waits.
func (s *Service) OpenMoment(
	ctx context.Context,
	r core.ClipRequest,
	width, height, fpsNum, fpsDen int,
	loop bool,
	openClip func(ctx context.Context, path string, loop bool) (FrameReader, error),
) (*MomentStream, string, error) {
	m, mode, err := s.openMoment(ctx, r, width, height, fpsNum, fpsDen, loop, openClip)
	if err != nil || m == nil {
		return m, mode, err
	}
	if said := s.speechesFor(r); len(said) > 0 {
		var lines []voiceLine
		for _, sp := range said {
			if pcm, ready := s.narrator.spoken(ctx, sp.ID, sp.room); ready {
				lines = append(lines, newVoiceLine(pcm, sp.at, sp.duck))
			}
		}
		if len(lines) > 0 {
			m.voice = newVoiceOver(lines...)
		}
		s.o.Logger.Info("onair narration", "moment", r.Moment, "channel", r.ChannelID, "phrases", len(said), "on_air", len(lines))
	}
	return m, mode, err
}

// ReadFrame returns the next picture and its sound, with the voice mixed in.
func (m *MomentStream) ReadFrame(video []byte) ([]byte, error) {
	tick := m.tick
	audio, err := m.readFrame(video)
	// A title held still while the programme opens may last any time.
	if err != nil || m.voice == nil || m.settledTitle {
		return audio, err
	}
	if audio == nil {
		audio = sliceTickAudio(nil, int(tick), m.fpsNum, m.fpsDen)
	}
	return m.voice.mix(audio), nil
}

const (
	voiceRate = 48000
	// duckSamples is how long the scene's sound takes to go down and back up.
	duckSamples = voiceRate / 4
)

// voiceLine is a phrase and where it goes. Positions are in samples of 48 kHz;
// the sound is 16-bit stereo.
type voiceLine struct {
	pcm        []byte
	start, end int64
	duck       float64
}

func newVoiceLine(pcm []byte, at, duck float64) voiceLine {
	start := int64(at * voiceRate)
	return voiceLine{pcm: pcm, start: start, end: start + int64(len(pcm)/4), duck: duck}
}

// voiceOver says each line once over a scene's sound, which goes down meanwhile.
type voiceOver struct {
	lines  []voiceLine
	at     int64
	gain   float64
	lowest float64
}

func newVoiceOver(lines ...voiceLine) *voiceOver {
	v := &voiceOver{lines: lines, gain: 1, lowest: 1}
	for _, l := range lines {
		v.lowest = min(v.lowest, l.duck)
	}
	return v
}

func (v *voiceOver) mix(audio []byte) []byte {
	samples := int64(len(audio) / 4)
	from := v.at
	v.at += samples
	var near []voiceLine
	for _, l := range v.lines {
		if from+samples > l.start-duckSamples && from < l.end {
			near = append(near, l)
		}
	}
	if len(near) == 0 && v.gain >= 1 {
		return audio
	}
	step := (1 - v.lowest) / duckSamples
	out := make([]byte, len(audio))
	copy(out, audio)
	for i := range samples {
		at, volume := from+i, 1.0
		for _, l := range near {
			if at >= l.start-duckSamples && at < l.end {
				volume = min(volume, l.duck)
			}
		}
		if v.gain > volume {
			v.gain = max(volume, v.gain-step)
		} else {
			v.gain = min(volume, v.gain+step)
		}
		for side := range int64(2) {
			o := (i*2 + side) * 2
			value := float64(int16(binary.LittleEndian.Uint16(out[o:]))) * v.gain
			for _, l := range near {
				if at >= l.start && at < l.end {
					value += float64(int16(binary.LittleEndian.Uint16(l.pcm[((at-l.start)*2+side)*2:])))
				}
			}
			binary.LittleEndian.PutUint16(out[o:], uint16(int16(max(-32768, min(32767, math.Round(value))))))
		}
	}
	return out
}
