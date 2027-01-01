package onair

import (
	"bufio"
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"math"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"sort"
	"strings"
	"sync"
	"time"
	"unicode"
	"unicode/utf8"

	"github.com/braedonsaunders/ether/internal/onair/scene"
)

const (
	// narratorRecipe changes when the same request would sound different.
	narratorRecipe = "qwen3-1.7b-base-int8/1"
	// narratorCacheBytes holds about 400 phrases.
	narratorCacheBytes = 256 << 20
	narratorUpload     = 50 << 20
	minVoiceSeconds    = 3
	maxVoiceSeconds    = 30
	voiceSampleRate    = 24000
	narratorRetry      = 5 * time.Minute
	// fitTolerance is silence at the end of every phrase.
	fitTolerance = .05
	fitTimeout   = 2 * time.Second
)

// NarratorVoice is a recording to clone and the words said in it.
type NarratorVoice struct {
	ID         string `json:"id"`
	Name       string `json:"name"`
	Transcript string `json:"transcript"`
	DurationMS int64  `json:"durationMs"`
	Digest     string `json:"digest"`
	CreatedAt  int64  `json:"createdAt"`
}

// Pronunciation makes the voice read a name another way.
type Pronunciation struct {
	Written string `json:"written"`
	Spoken  string `json:"spoken"`
}

// speech is one phrase to make. ID is the hash of everything that shapes it.
type speech struct {
	ID         string `json:"id"`
	Text       string `json:"text"`
	Status     string `json:"status"` // queued, working, done or error
	Progress   int    `json:"progress"`
	Error      string `json:"error,omitempty"`
	DurationMS int64  `json:"durationMs,omitempty"`

	voice     NarratorVoice
	mood      string
	intensity string
	seed      int
	test      bool
	before    time.Time
	touched   time.Time
	cancel    context.CancelFunc
}

// narrator keeps the voices and makes phrases in the separate voice service,
// one at a time: the ones somebody is testing first, then the next to air.
type narrator struct {
	url    string
	dir    string // voices, with the rest of the owner's data
	cache  string // phrases, which can be made again
	ffmpeg func() string
	log    *slog.Logger
	client *http.Client
	wake   chan struct{}

	mu     sync.Mutex
	saved  narratorData
	jobs   map[string]*speech
	failed map[string]time.Time

	fitting sync.Mutex
}

type narratorData struct {
	Voices         []NarratorVoice `json:"voices"`
	Pronunciations []Pronunciation `json:"pronunciations"`
}

func newNarrator(o Options, url string) *narrator {
	n := &narrator{
		url: strings.TrimRight(strings.TrimSpace(url), "/"), dir: filepath.Join(filepath.Dir(o.AssetDir), "narrator"),
		cache: filepath.Join(o.Dir, "narration"), ffmpeg: o.FFmpeg, log: o.Logger, client: &http.Client{},
		wake: make(chan struct{}, 1), jobs: map[string]*speech{}, failed: map[string]time.Time{},
	}
	path := filepath.Join(n.dir, "narrator.json")
	b, err := os.ReadFile(path)
	if err == nil {
		if err = json.Unmarshal(b, &n.saved); err != nil {
			// Keep the damaged list aside instead of saving over it.
			n.saved = narratorData{}
			err = errors.Join(err, os.Rename(path, path+".damaged"))
		}
	}
	if err != nil && !errors.Is(err, os.ErrNotExist) {
		n.log.Error("onair: narrator voices could not be read", "error", err)
	}
	return n
}

func (n *narrator) configured() bool { return n != nil && n.url != "" }

// save is called with n.mu held.
func (n *narrator) save(next narratorData) error {
	b, err := json.MarshalIndent(next, "", "  ")
	if err != nil {
		return err
	}
	if err = os.MkdirAll(n.dir, 0o750); err != nil {
		return err
	}
	if err = writeWhole(filepath.Join(n.dir, "narrator.json"), b); err != nil {
		return err
	}
	n.saved = next
	return nil
}

func writeWhole(path string, b []byte) error {
	part := path + ".part"
	if err := os.WriteFile(part, b, 0o640); err != nil {
		return err
	}
	return os.Rename(part, path)
}

func (n *narrator) voicePath(id string) string { return filepath.Join(n.dir, id+".wav") }

func (n *narrator) voice(id string) (NarratorVoice, bool) {
	n.mu.Lock()
	defer n.mu.Unlock()
	i := slices.IndexFunc(n.saved.Voices, func(v NarratorVoice) bool { return v.ID == id })
	if i < 0 {
		return NarratorVoice{}, false
	}
	return n.saved.Voices[i], true
}

func voiceText(name, transcript string) (string, string, error) {
	name, transcript = strings.Join(strings.Fields(name), " "), strings.Join(strings.Fields(transcript), " ")
	if name == "" || utf8.RuneCountInString(name) > 80 {
		return "", "", errors.New("Give the voice a name of up to 80 letters.")
	}
	if transcript == "" || utf8.RuneCountInString(transcript) > 1000 {
		return "", "", errors.New("Write exactly what is said in the recording.")
	}
	return name, transcript, nil
}

// addVoice converts a recording in any format to the one the engine reads.
func (n *narrator) addVoice(ctx context.Context, name, transcript string, recording io.Reader) (NarratorVoice, error) {
	name, transcript, err := voiceText(name, transcript)
	if err != nil {
		return NarratorVoice{}, err
	}
	if err = os.MkdirAll(n.dir, 0o750); err != nil {
		return NarratorVoice{}, err
	}
	v := NarratorVoice{ID: newID(), Name: name, Transcript: transcript, CreatedAt: time.Now().UnixMilli()}
	upload, err := os.CreateTemp(n.dir, "upload-")
	if err != nil {
		return NarratorVoice{}, err
	}
	defer os.Remove(upload.Name())
	_, err = io.Copy(upload, recording)
	if err = errors.Join(err, upload.Close()); err != nil {
		return NarratorVoice{}, err
	}
	pcm, err := n.decode(ctx, voiceSampleRate, 1, "-t", fmt.Sprint(maxVoiceSeconds+1), "-i", upload.Name())
	if err != nil {
		return NarratorVoice{}, errors.New("This file has no sound that can be read.")
	}
	seconds := float64(len(pcm)) / 2 / voiceSampleRate
	if seconds < minVoiceSeconds || seconds > maxVoiceSeconds+.5 {
		return NarratorVoice{}, fmt.Errorf("Use a recording of %d to %d seconds.", minVoiceSeconds, maxVoiceSeconds)
	}
	wav := append(wavHeader(len(pcm), voiceSampleRate, 1), pcm...)
	sum := sha256.Sum256(wav)
	v.DurationMS, v.Digest = int64(seconds*1000), hex.EncodeToString(sum[:])
	if err = writeWhole(n.voicePath(v.ID), wav); err != nil {
		return NarratorVoice{}, err
	}
	n.mu.Lock()
	defer n.mu.Unlock()
	next := n.saved
	next.Voices = append(slices.Clone(next.Voices), v)
	if err = n.save(next); err != nil {
		os.Remove(n.voicePath(v.ID))
		return NarratorVoice{}, err
	}
	return v, nil
}

func (n *narrator) editVoice(id, name, transcript string) (NarratorVoice, error) {
	name, transcript, err := voiceText(name, transcript)
	if err != nil {
		return NarratorVoice{}, err
	}
	n.mu.Lock()
	defer n.mu.Unlock()
	next := n.saved
	next.Voices = slices.Clone(next.Voices)
	for i := range next.Voices {
		if next.Voices[i].ID == id {
			next.Voices[i].Name, next.Voices[i].Transcript = name, transcript
			return next.Voices[i], n.save(next)
		}
	}
	return NarratorVoice{}, ErrNotFound
}

func (n *narrator) deleteVoice(id string) error {
	n.mu.Lock()
	defer n.mu.Unlock()
	next := n.saved
	next.Voices = slices.DeleteFunc(slices.Clone(next.Voices), func(v NarratorVoice) bool { return v.ID == id })
	if len(next.Voices) == len(n.saved.Voices) {
		return ErrNotFound
	}
	if err := n.save(next); err != nil {
		return err
	}
	return os.Remove(n.voicePath(id))
}

func (n *narrator) setPronunciations(list []Pronunciation) ([]Pronunciation, error) {
	out := []Pronunciation{}
	seen := map[string]bool{}
	for _, p := range list {
		p.Written, p.Spoken = strings.Join(strings.Fields(p.Written), " "), strings.Join(strings.Fields(p.Spoken), " ")
		key := strings.ToLower(p.Written)
		if p.Written == "" || p.Spoken == "" || seen[key] {
			continue
		}
		if utf8.RuneCountInString(p.Written) > 100 || utf8.RuneCountInString(p.Spoken) > 200 || len(out) == 500 {
			return nil, errors.New("The pronunciation list is too long.")
		}
		seen[key] = true
		out = append(out, p)
	}
	n.mu.Lock()
	defer n.mu.Unlock()
	next := n.saved
	next.Pronunciations = out
	return out, n.save(next)
}

// pronounce replaces whole words, whatever their capitals, longest first.
func pronounce(text string, list []Pronunciation) string {
	list = slices.Clone(list)
	sort.SliceStable(list, func(i, j int) bool { return len(list[i].Written) > len(list[j].Written) })
	rs := []rune(text)
	word := func(i int) bool { return i >= 0 && i < len(rs) && (unicode.IsLetter(rs[i]) || unicode.IsDigit(rs[i])) }
	var out strings.Builder
scan:
	for i := 0; i < len(rs); {
		for _, p := range list {
			end := i + utf8.RuneCountInString(p.Written)
			if end <= len(rs) && !word(i-1) && !word(end) && strings.EqualFold(string(rs[i:end]), p.Written) {
				out.WriteString(p.Spoken)
				i = end
				continue scan
			}
		}
		out.WriteRune(rs[i])
		i++
	}
	return out.String()
}

func (n *narrator) speech(text string, want scene.Narration) (speech, error) {
	v, ok := n.voice(want.VoiceID)
	if !ok {
		return speech{}, errors.New("Choose a voice.")
	}
	n.mu.Lock()
	text = pronounce(strings.Join(strings.Fields(text), " "), n.saved.Pronunciations)
	n.mu.Unlock()
	if text == "" {
		return speech{}, errors.New("Write what the narrator says.")
	}
	if utf8.RuneCountInString(text) > maxNarrationText {
		return speech{}, errors.New("This phrase is too long.")
	}
	if !narrationMoods[want.Mood] || !narrationIntensities[want.Intensity] || want.Seed < 0 || want.Seed > maxNarrationSeed {
		return speech{}, errors.New("Choose a mood.")
	}
	intensity := want.Intensity
	if want.Mood == "neutral" {
		intensity = "normal"
	}
	b, err := json.Marshal([]any{narratorRecipe, v.Digest, v.Transcript, text, want.Mood, intensity, want.Seed})
	if err != nil {
		return speech{}, err
	}
	sum := sha256.Sum256(b)
	return speech{ID: hex.EncodeToString(sum[:16]), Text: text, Status: "queued", voice: v, mood: want.Mood, intensity: intensity, seed: want.Seed}, nil
}

func speechID(id string) bool {
	b, err := hex.DecodeString(id)
	return err == nil && len(b) == 16
}

func (n *narrator) soundPath(id string) string { return filepath.Join(n.cache, id+".pcm") }

// sound is a finished phrase: 48 kHz, 16-bit stereo.
func (n *narrator) sound(id string) ([]byte, bool) {
	if !speechID(id) {
		return nil, false
	}
	return n.read(id)
}

func (n *narrator) read(name string) ([]byte, bool) {
	pcm, err := os.ReadFile(n.soundPath(name))
	if err != nil || len(pcm) < 4 {
		return nil, false
	}
	now := time.Now()
	_ = os.Chtimes(n.soundPath(name), now, now)
	return pcm[:len(pcm)&^3], true
}

// spoken is a finished phrase for a place of room seconds. One that takes
// longer is said faster, in the same tone; a shorter one stays as it is.
func (n *narrator) spoken(ctx context.Context, id string, room float64) ([]byte, bool) {
	length, ok := n.finished(id)
	if !ok {
		return nil, false
	}
	if room <= 0 || length.Seconds() <= room+fitTolerance {
		return n.sound(id)
	}
	n.fitting.Lock()
	defer n.fitting.Unlock()
	name := fmt.Sprintf("%s-%d", id, int64(room*1000))
	if pcm, ok := n.read(name); ok {
		return pcm, true
	}
	ctx, cancel := context.WithTimeout(ctx, fitTimeout)
	defer cancel()
	pcm, err := n.decode(ctx, voiceRate, 2, "-f", "s16le", "-ar", fmt.Sprint(voiceRate), "-ac", "2", "-i", n.soundPath(id), "-af", faster(length.Seconds()/room))
	pcm = pcm[:min(len(pcm), int(room*voiceRate)*4)&^3]
	if err != nil || len(pcm) == 0 {
		n.log.Warn("onair: narration could not be made faster", "error", err)
		return nil, false
	}
	if err = writeWhole(n.soundPath(name), pcm); err != nil {
		n.log.Warn("onair: faster narration was not kept", "error", err)
	}
	return pcm, true
}

// faster is the ffmpeg filter for a rate above 1. Each step of it keeps every
// sound only up to twice the speed.
func faster(rate float64) string {
	var steps []string
	for ; rate > 2; rate /= 2 {
		steps = append(steps, "atempo=2")
	}
	return strings.Join(append(steps, fmt.Sprintf("atempo=%.4f", rate)), ",")
}

func (n *narrator) finished(id string) (time.Duration, bool) {
	if !speechID(id) {
		return 0, false
	}
	info, err := os.Stat(n.soundPath(id))
	if err != nil || info.Size() < 4 {
		return 0, false
	}
	return time.Duration(info.Size()/4) * time.Second / voiceRate, true
}

// test asks for a phrase somebody is waiting to hear. It goes ahead of the
// ones for the air, which can start again later.
func (n *narrator) test(sp speech) speech {
	if length, ok := n.finished(sp.ID); ok {
		sp.Status, sp.Progress, sp.DurationMS = "done", 100, length.Milliseconds()
		return sp
	}
	n.mu.Lock()
	defer n.mu.Unlock()
	j := n.jobs[sp.ID]
	if j == nil || j.Status == "error" || j.Status == "done" {
		j = &sp
		n.jobs[sp.ID] = j
	}
	j.test, j.touched = true, time.Now()
	delete(n.failed, sp.ID)
	for _, other := range n.jobs {
		if other.Status == "working" && !other.test && other.cancel != nil {
			other.cancel()
		}
	}
	n.poke()
	return *j
}

func (n *narrator) status(id string) (speech, error) {
	n.mu.Lock()
	defer n.mu.Unlock()
	j, ok := n.jobs[id]
	if ok && j.Status != "done" {
		j.touched = time.Now()
		return *j, nil
	}
	length, done := n.finished(id)
	if !done {
		return speech{}, ErrNotFound
	}
	out := speech{ID: id, Status: "done", Progress: 100, DurationMS: length.Milliseconds()}
	if ok {
		out.Text = j.Text
	}
	return out, nil
}

// drop cancels a test nobody waits for any more.
func (n *narrator) drop(id string) {
	n.mu.Lock()
	defer n.mu.Unlock()
	j := n.jobs[id]
	if j == nil || !j.test {
		return
	}
	j.test = false
	if j.cancel != nil {
		j.cancel()
	}
	delete(n.jobs, id)
}

func (n *narrator) poke() {
	select {
	case n.wake <- struct{}{}:
	default:
	}
}

// schedule replaces the phrases waiting to be made for the air. list has the
// soonest first, and may repeat a phrase.
func (n *narrator) schedule(list []sceneSpeech) {
	now := time.Now()
	wanted := map[string]bool{}
	var once []speech
	for _, sp := range list {
		if !wanted[sp.ID] {
			wanted[sp.ID] = true
			once = append(once, sp.speech)
		}
	}
	n.mu.Lock()
	defer n.mu.Unlock()
	for id, until := range n.failed {
		if now.After(until) {
			delete(n.failed, id)
		}
	}
	for id, j := range n.jobs {
		waiting := j.Status == "queued" && !j.test && !wanted[id]
		forgotten := j.Status != "working" && now.Sub(j.touched) > 10*time.Minute && !wanted[id]
		if waiting || forgotten {
			delete(n.jobs, id)
		}
	}
	for _, sp := range once {
		if _, ok := n.failed[sp.ID]; ok {
			continue
		}
		if _, ok := n.finished(sp.ID); ok {
			continue
		}
		if j := n.jobs[sp.ID]; j != nil && (j.Status == "queued" || j.Status == "working") {
			j.before = sp.before
			continue
		}
		sp.touched = now
		n.jobs[sp.ID] = &sp
	}
}

// next takes the phrase to make now.
func (n *narrator) next(ctx context.Context) (*speech, context.Context) {
	n.mu.Lock()
	defer n.mu.Unlock()
	var best *speech
	for _, j := range n.jobs {
		if j.Status != "queued" {
			continue
		}
		if best == nil || (j.test && !best.test) || (j.test == best.test && sooner(j, best)) {
			best = j
		}
	}
	if best == nil {
		return nil, nil
	}
	best.Status, best.Progress = "working", 0
	ctx, best.cancel = context.WithCancel(ctx)
	return best, ctx
}

func sooner(a, b *speech) bool {
	if a.test {
		return a.touched.Before(b.touched)
	}
	return a.before.Before(b.before)
}

// prepare asks for the phrases in list, and fits the finished ones to their
// places.
func (n *narrator) prepare(ctx context.Context, list []sceneSpeech) {
	n.schedule(list)
	for _, sp := range list {
		n.spoken(ctx, sp.ID, sp.room)
	}
}

// run makes phrases until ctx ends. upcoming lists the ones the channels being
// watched will need.
func (n *narrator) run(ctx context.Context, upcoming func(context.Context) []sceneSpeech) {
	tick := time.NewTicker(time.Minute)
	defer tick.Stop()
	for {
		n.prepare(ctx, upcoming(ctx))
		for ctx.Err() == nil {
			j, jobCtx := n.next(ctx)
			if j == nil {
				break
			}
			n.work(jobCtx, j)
			n.prepare(ctx, upcoming(ctx))
		}
		select {
		case <-ctx.Done():
			return
		case <-tick.C:
		case <-n.wake:
		}
	}
}

func (n *narrator) work(ctx context.Context, j *speech) {
	pcm, err := n.make(ctx, j)
	if err == nil {
		err = os.MkdirAll(n.cache, 0o750)
	}
	if err == nil {
		err = writeWhole(n.soundPath(j.ID), pcm)
	}
	n.mu.Lock()
	stopped := ctx.Err() != nil
	j.cancel()
	j.cancel, j.touched = nil, time.Now()
	switch {
	case err == nil:
		j.Status, j.Progress = "done", 100
	case stopped:
		// Interrupted for a test, or shutting down: it can start again.
		j.Status, j.Progress = "queued", 0
	default:
		j.Status, j.Error = "error", err.Error()
		n.failed[j.ID] = time.Now().Add(narratorRetry)
	}
	n.mu.Unlock()
	if err == nil {
		n.evict()
		n.log.Info("onair: narration ready", "letters", utf8.RuneCountInString(j.Text), "seconds", len(pcm)/4/voiceRate)
	} else if !stopped {
		n.log.Warn("onair: narration failed", "error", err)
	}
}

// make asks the voice service for one phrase and follows its progress.
func (n *narrator) make(ctx context.Context, j *speech) ([]byte, error) {
	reference, err := os.ReadFile(n.voicePath(j.voice.ID))
	if err != nil {
		return nil, errors.New("The voice's recording is missing.")
	}
	body, err := json.Marshal(map[string]any{
		"text": j.Text, "reference": reference, "transcript": j.voice.Transcript, "mood": j.mood, "intensity": j.intensity, "seed": j.seed,
	})
	if err != nil {
		return nil, err
	}
	ctx, cancel := context.WithTimeout(ctx, 12*time.Minute)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, n.url+"/speak", bytes.NewReader(body))
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", "application/json")
	res, err := n.client.Do(req)
	if err != nil {
		return nil, errors.New("The voice service isn't answering.")
	}
	defer res.Body.Close()
	if res.StatusCode == http.StatusServiceUnavailable {
		return nil, errors.New("The voice model is still downloading.")
	}
	if res.StatusCode != http.StatusOK {
		message, _ := io.ReadAll(io.LimitReader(res.Body, 300))
		return nil, fmt.Errorf("The voice service refused the phrase: %s", strings.TrimSpace(string(message)))
	}
	lines := bufio.NewScanner(io.LimitReader(res.Body, 16<<20))
	lines.Buffer(make([]byte, 64<<10), 8<<20)
	for lines.Scan() {
		var e struct {
			Progress int    `json:"progress"`
			Audio    []byte `json:"audio"`
			Error    string `json:"error"`
		}
		if json.Unmarshal(lines.Bytes(), &e) != nil {
			break
		}
		if e.Error != "" {
			return nil, errors.New("The voice engine failed.")
		}
		n.mu.Lock()
		j.Progress = max(j.Progress, min(99, e.Progress))
		n.mu.Unlock()
		if len(e.Audio) > 0 {
			return n.finish(ctx, e.Audio)
		}
	}
	return nil, errors.New("The voice service stopped before the end.")
}

// finish converts a phrase to the sound of a channel, at an even volume.
func (n *narrator) finish(ctx context.Context, wav []byte) ([]byte, error) {
	file, err := os.CreateTemp("", "narration-*.wav")
	if err != nil {
		return nil, err
	}
	defer os.Remove(file.Name())
	_, err = file.Write(wav)
	if err = errors.Join(err, file.Close()); err != nil {
		return nil, err
	}
	pcm, err := n.decode(ctx, voiceRate, 2, "-i", file.Name())
	if err != nil {
		return nil, errors.New("The voice engine failed.")
	}
	if pcm = level(pcm); len(pcm) == 0 {
		return nil, errors.New("The voice engine made no sound.")
	}
	return pcm, nil
}

// decode reads sound with ffmpeg. input ends with the file.
func (n *narrator) decode(ctx context.Context, rate, channels int, input ...string) ([]byte, error) {
	ffmpeg := "ffmpeg"
	if n.ffmpeg != nil && n.ffmpeg() != "" {
		ffmpeg = n.ffmpeg()
	}
	ctx, cancel := context.WithTimeout(ctx, time.Minute)
	defer cancel()
	args := append([]string{"-v", "error", "-nostdin", "-protocol_whitelist", "file,pipe"}, input...)
	args = append(args, "-map", "0:a:0", "-ac", fmt.Sprint(channels), "-ar", fmt.Sprint(rate), "-f", "s16le", "pipe:1")
	return exec.CommandContext(ctx, ffmpeg, args...).Output()
}

// level cuts the silence around a phrase and brings every phrase to the same
// loudness, without clipping. pcm is 16-bit stereo.
func level(pcm []byte) []byte {
	const (
		quiet  = 180                // about -45 dB
		target = 4100               // about -18 dB
		limit  = 29000              // about -1 dB
		margin = voiceRate / 20 * 4 // 50 ms
	)
	pcm = pcm[:len(pcm)&^3]
	value := func(i int) float64 { return math.Abs(float64(int16(binary.LittleEndian.Uint16(pcm[i:])))) }
	first, last, peak, sum, count := -1, 0, 0.0, 0.0, 0.0
	for i := 0; i < len(pcm); i += 2 {
		if v := value(i); v > quiet {
			if first < 0 {
				first = i
			}
			last, peak = i, max(peak, v)
			sum += v * v
			count++
		}
	}
	if first < 0 {
		return nil
	}
	gain := min(target/math.Sqrt(sum/count), limit/peak, 8)
	out := bytes.Clone(pcm[max(0, first-margin)&^3 : min(len(pcm), (last+margin)&^3+4)])
	for i := 0; i < len(out); i += 2 {
		v := math.Round(float64(int16(binary.LittleEndian.Uint16(out[i:]))) * gain)
		binary.LittleEndian.PutUint16(out[i:], uint16(int16(v)))
	}
	return out
}

func wavHeader(size, rate, channels int) []byte {
	b := make([]byte, 0, 44)
	b = append(b, "RIFF"...)
	b = binary.LittleEndian.AppendUint32(b, uint32(36+size))
	b = append(b, "WAVEfmt "...)
	b = binary.LittleEndian.AppendUint32(b, 16)
	b = binary.LittleEndian.AppendUint16(b, 1)
	b = binary.LittleEndian.AppendUint16(b, uint16(channels))
	b = binary.LittleEndian.AppendUint32(b, uint32(rate))
	b = binary.LittleEndian.AppendUint32(b, uint32(rate*channels*2))
	b = binary.LittleEndian.AppendUint16(b, uint16(channels*2))
	b = binary.LittleEndian.AppendUint16(b, 16)
	b = append(b, "data"...)
	return binary.LittleEndian.AppendUint32(b, uint32(size))
}

// evict removes the phrases unused for longest when they pass the limit.
func (n *narrator) evict() {
	type sound struct {
		path string
		size int64
		used time.Time
	}
	var all []sound
	var total int64
	paths, _ := filepath.Glob(filepath.Join(n.cache, "*.pcm"))
	for _, path := range paths {
		if info, err := os.Stat(path); err == nil {
			all = append(all, sound{path, info.Size(), info.ModTime()})
			total += info.Size()
		}
	}
	sort.Slice(all, func(i, j int) bool { return all[i].used.Before(all[j].used) })
	for _, f := range all {
		if total <= narratorCacheBytes {
			return
		}
		if os.Remove(f.path) == nil {
			total -= f.size
		}
	}
}

// upcomingSpeech lists the phrases of the scenes about to air where somebody
// is watching.
func (s *Service) upcomingSpeech(ctx context.Context) []sceneSpeech {
	if s.o.Narrations == nil || (s.o.Enabled != nil && !s.o.Enabled()) {
		return nil
	}
	type place struct {
		id   string
		room float64
	}
	var out []sceneSpeech
	seen := map[place]bool{}
	for _, r := range s.o.Narrations(ctx) {
		for _, sp := range s.speechesFor(r) {
			if at := (place{sp.ID, sp.room}); !seen[at] {
				seen[at] = true
				sp.before = r.Boundary
				out = append(out, sp)
			}
		}
	}
	return out
}
