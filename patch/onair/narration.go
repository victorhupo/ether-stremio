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
)

// SceneNarration is a phrase a cloned voice says while a full-screen scene is
// on. The names in it are filled for each airing, so the voice is made minutes
// ahead and mixed in on air; it is never part of the scene's saved movie.
type SceneNarration struct {
	// Text may have the same names as a text layer: {now.title}, {next.title},
	// {later.title} and {channel.name}.
	Text      string  `json:"text"`
	VoiceID   string  `json:"voiceId"`
	Mood      string  `json:"mood"`      // one of narrationMoods
	Intensity string  `json:"intensity"` // light, normal or strong
	At        float64 `json:"at"`        // seconds into the scene
	Duck      float64 `json:"duck"`      // volume of the scene's sound meanwhile, 0 to 1
	Seed      int     `json:"seed"`      // another number is another take
}

const (
	narrationNow     = "narration.now"
	narrationNext    = "narration.next"
	narrationLater   = "narration.later"
	maxNarrationText = 300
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

func (n *SceneNarration) valid(duration float64) bool {
	return utf8.RuneCountInString(n.Text) <= maxNarrationText && narrationMoods[n.Mood] && narrationIntensities[n.Intensity] &&
		n.At >= 0 && n.At < duration && n.Duck >= 0 && n.Duck <= 1 && n.Seed >= 0 && n.Seed <= maxNarrationSeed
}

// repairNarration keeps a drafted or imported scene's narration usable.
func repairNarration(sm map[string]any, role string, duration float64) {
	n, ok := sm["narration"].(map[string]any)
	if !ok || !narratedRole(role) {
		delete(sm, "narration")
		return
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
	sm["narration"] = map[string]any{
		"text": string(text), "voiceId": strOr(n["voiceId"], ""), "mood": mood, "intensity": intensity,
		"at": within(n["at"], .5, max(0, duration-.5)), "duck": within(n["duck"], .3, 1), "seed": int(within(n["seed"], 42, maxNarrationSeed)),
	}
}

// unnarrated is the scene its movie is made from: changing the phrase must not
// render the scene again.
func unnarrated(sc StyleScene) StyleScene {
	sc.Narration = nil
	return sc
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
func (n *SceneNarration) phrase(around narrationNames, channel string) string {
	const next, later = "{next.title}", "{later.title}"
	names := map[string]string{"{now.title}": around.Now, next: around.Next, later: around.Later, "{channel.name}": channel}
	for token, name := range names {
		names[token] = strings.TrimSpace(name)
	}
	var kept []string
	for _, sentence := range sentences(standardNames.Replace(n.Text)) {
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

// narration returns the phrase settings and the length of the scene r will
// show. The length is 0 for a scene that repeats.
func (s *Service) narration(r core.ClipRequest) (SceneNarration, float64, bool) {
	if s == nil || !s.narrator.configured() || r.AssetDigest != "" || r.ReelClipID != "" || !narratedRole(r.Moment) {
		return SceneNarration{}, 0, false
	}
	sc, ok := s.sceneFor(r)
	if !ok || sc.Narration == nil || strings.TrimSpace(sc.Narration.Text) == "" {
		return SceneNarration{}, 0, false
	}
	duration := sc.Document.Duration
	if assetLoop(r.Moment) {
		duration = 0
	}
	return *sc.Narration, duration, true
}

// Narrated tells the channel whether r's scene has a voice, which needs the
// names of the programmes around it.
func (s *Service) Narrated(r core.ClipRequest) bool {
	_, _, ok := s.narration(r)
	return ok
}

// BindNarration gives r the names its phrase may say.
func BindNarration(r core.ClipRequest, now, next, later string) {
	r.Bind[narrationNow], r.Bind[narrationNext], r.Bind[narrationLater] = now, next, later
}

func (s *Service) speechFor(r core.ClipRequest) (speech, SceneNarration, float64, bool) {
	n, duration, ok := s.narration(r)
	if !ok {
		return speech{}, n, 0, false
	}
	text := n.phrase(narrationNames{r.Bind[narrationNow], r.Bind[narrationNext], r.Bind[narrationLater]}, r.Bind["channel.name"])
	sp, err := s.narrator.speech(text, n)
	if err != nil {
		return speech{}, n, 0, false
	}
	return sp, n, duration, true
}

// OpenMoment opens the scene and, when its phrase is ready, the voice over it.
// A phrase that isn't ready in time is left out: the scene never waits.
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
	if sp, n, duration, ok := s.speechFor(r); ok {
		if pcm, ready := s.narrator.sound(sp.ID); ready {
			m.voice = newVoiceOver(pcm, n.At, duration, n.Duck)
		}
		s.o.Logger.Info("onair narration", "moment", r.Moment, "channel", r.ChannelID, "on_air", m.voice != nil)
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

// voiceOver says a phrase once over a scene's sound. Positions are in samples
// of 48 kHz; the sound is 16-bit stereo.
type voiceOver struct {
	pcm        []byte
	start, end int64
	at         int64
	duck, gain float64
}

// newVoiceOver starts at the chosen second, or earlier if the phrase would not
// end with the scene. One longer than the scene is not said at all.
func newVoiceOver(pcm []byte, at, duration, duck float64) *voiceOver {
	length := int64(len(pcm) / 4)
	start := int64(at * voiceRate)
	if duration > 0 {
		start = min(start, int64(duration*voiceRate)-length)
	}
	if length == 0 || start < 0 {
		return nil
	}
	return &voiceOver{pcm: pcm, start: start, end: start + length, duck: duck, gain: 1}
}

func (v *voiceOver) mix(audio []byte) []byte {
	samples := int64(len(audio) / 4)
	from := v.at
	v.at += samples
	if v.at <= v.start-duckSamples || (from >= v.end && v.gain >= 1) {
		return audio
	}
	step := (1 - v.duck) / duckSamples
	out := make([]byte, len(audio))
	copy(out, audio)
	for i := range samples {
		at := from + i
		if at >= v.start-duckSamples && at < v.end {
			v.gain = max(v.duck, v.gain-step)
		} else {
			v.gain = min(1, v.gain+step)
		}
		for side := range int64(2) {
			o := (i*2 + side) * 2
			value := float64(int16(binary.LittleEndian.Uint16(out[o:]))) * v.gain
			if at >= v.start && at < v.end {
				value += float64(int16(binary.LittleEndian.Uint16(v.pcm[((at-v.start)*2+side)*2:])))
			}
			binary.LittleEndian.PutUint16(out[o:], uint16(int16(max(-32768, min(32767, math.Round(value))))))
		}
	}
	return out
}

func validateNarration(sc StyleScene, where string, duration float64) error {
	if n := sc.Narration; n != nil && narratedRole(sc.Role) && !n.valid(duration) {
		return fmt.Errorf("%s: check the narration's text, mood, start and volume", where)
	}
	return nil
}
