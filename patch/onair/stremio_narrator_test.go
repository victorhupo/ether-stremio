package onair

import (
	"bytes"
	"context"
	"encoding/binary"
	"encoding/json"
	"io"
	"log/slog"
	"math"
	mimeparts "mime/multipart"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/braedonsaunders/ether/internal/core"
	"github.com/go-chi/chi/v5"
)

func TestStremioNarratorPhrases(t *testing.T) {
	const both = "A seguir, {next.title}. Depois, {later.title}."
	for _, c := range []struct{ text, next, later, want string }{
		{both, "Grachi", "As Visões da Raven", "A seguir, Grachi. Depois, As Visões da Raven."},
		{both, "Dr. Who", "Kim Possible", "A seguir, Dr. Who. Depois, Kim Possible."},
		// Two episodes in a row, and the end of the schedule.
		{both, "Grachi", "Grachi", "A seguir, Grachi."},
		{both, "Grachi", "", "A seguir, Grachi."},
		{both, "", "", ""},
		{"Agora {next.title}, depois {later.title}", "Grachi", "Grachi", "Agora Grachi, depois Grachi"},
		{"Mais tarde, {later.title}.", "Grachi", "Grachi", "Mais tarde, Grachi."},
		{"Você viu {now.title}. A seguir, {next.title}.", "Grachi", "", "Você viu Lizzie. A seguir, Grachi."},
		// Saved with the first names the narrator had.
		{"Agora, {now}. Depois, {next}.", "Grachi", "Raven", "Agora, Grachi. Depois, Raven."},
		{"Você está no {channel}!\nA seguir, {next.title}…  Fique aí!", "Grachi", "", "Você está no Meu Canal! A seguir, Grachi… Fique aí!"},
	} {
		n := SceneNarration{Text: c.text}
		if got := n.phrase(narrationNames{"Lizzie", c.next, c.later}, "Meu Canal"); got != c.want {
			t.Errorf("%q with %q and %q: %q, want %q", c.text, c.next, c.later, got, c.want)
		}
	}
	list := []Pronunciation{{"Kim", "Quim"}, {"Kim Possible", "Quim Póssibou"}, {"É", "eh"}}
	if got := pronounce("Agora, KIM possible. Kimberly e Kim. É já, café.", list); got != "Agora, Quim Póssibou. Kimberly e Quim. eh já, café." {
		t.Errorf("pronunciations: %q", got)
	}
}

// constant is stereo sound with the same value all along.
func constant(value int16, samples int) []byte {
	out := make([]byte, 0, samples*4)
	for range samples * 2 {
		out = binary.LittleEndian.AppendUint16(out, uint16(value))
	}
	return out
}

func sampleAt(pcm []byte, sample int) int {
	return int(int16(binary.LittleEndian.Uint16(pcm[sample*4:])))
}

func TestStremioNarratorMixesOverTheScene(t *testing.T) {
	const tick = voiceRate / 30
	music := constant(10000, tick)
	// One second of voice from second 1, over four seconds of music.
	v := newVoiceOver(constant(2000, voiceRate), 1, 4, .3)
	var out []byte
	for range 4 * 30 {
		out = append(out, v.mix(music)...)
	}
	for at, want := range map[float64]int{.5: 10000, 1.1: 5000, 1.9: 5000, 2.1: 7000 - 1200, 2.5: 10000, 3.9: 10000} {
		if got := sampleAt(out, int(at*voiceRate)); math.Abs(float64(got-want)) > 30 {
			t.Errorf("at %.1f s the sound is %d, want %d", at, got, want)
		}
	}
	if sampleAt(music, 0) != 10000 || sampleAt(music, tick-1) != 10000 {
		t.Error("the scene's own sound was changed")
	}
	loud := newVoiceOver(constant(30000, voiceRate), 0, 0, 1)
	if got := sampleAt(loud.mix(music), 10); got != 32767 {
		t.Errorf("loud sounds give %d", got)
	}
	// A phrase starts earlier to end with the scene; a longer one is left out.
	if v := newVoiceOver(constant(1, 3*voiceRate), 2, 4, .3); v == nil || v.start != voiceRate {
		t.Errorf("late phrase: %+v", v)
	}
	if v := newVoiceOver(constant(1, 5*voiceRate), 0, 4, .3); v != nil {
		t.Error("a phrase longer than the scene was kept")
	}
	if v := newVoiceOver(constant(1, 5*voiceRate), 0, 0, .3); v == nil {
		t.Error("a scene that repeats has room for any phrase")
	}
}

func TestStremioNarratorLevelsTheVoice(t *testing.T) {
	quiet := append(constant(0, voiceRate), constant(1000, voiceRate)...)
	quiet = append(quiet, constant(0, 2*voiceRate)...)
	out := level(quiet)
	if seconds := float64(len(out)) / 4 / voiceRate; seconds < 1 || seconds > 1.2 {
		t.Errorf("the phrase lasts %.2f s", seconds)
	}
	if got := sampleAt(out, voiceRate/2); got != 4100 {
		t.Errorf("the volume is %d", got)
	}
	if level(constant(0, 1000)) != nil {
		t.Error("silence is not a phrase")
	}
}

// fakeVoiceService answers as the real one: progress, then a WAV at 24 kHz.
func fakeVoiceService(t *testing.T, calls *atomic.Int32, hold <-chan struct{}) *httptest.Server {
	t.Helper()
	mux := http.NewServeMux()
	mux.HandleFunc("GET /health", func(w http.ResponseWriter, _ *http.Request) {
		_, _ = io.WriteString(w, `{"state":"ready","percent":100}`)
	})
	mux.HandleFunc("POST /speak", func(w http.ResponseWriter, r *http.Request) {
		calls.Add(1)
		var in map[string]any
		if json.NewDecoder(r.Body).Decode(&in) != nil || in["transcript"] != "Uma frase gravada." || in["reference"] == "" {
			http.Error(w, "bad request", http.StatusBadRequest)
			return
		}
		send := func(v any) {
			_ = json.NewEncoder(w).Encode(v)
			_ = http.NewResponseController(w).Flush()
		}
		send(map[string]any{"progress": 40})
		if hold != nil {
			select {
			case <-hold:
			case <-r.Context().Done():
				return
			}
		}
		if strings.Contains(in["text"].(string), "falha") {
			send(map[string]any{"error": "no"})
			return
		}
		pcm := constant(8000, voiceSampleRate/2) // one second in mono
		send(map[string]any{"progress": 100, "audio": append(wavHeader(len(pcm), voiceSampleRate, 1), pcm...)})
	})
	srv := httptest.NewServer(mux)
	t.Cleanup(srv.Close)
	return srv
}

func eventually(t *testing.T, what string, done func() bool) {
	t.Helper()
	for deadline := time.Now().Add(20 * time.Second); time.Now().Before(deadline); time.Sleep(20 * time.Millisecond) {
		if done() {
			return
		}
	}
	t.Fatalf("timed out: %s", what)
}

func call(t *testing.T, h http.Handler, method, path, contentType string, body []byte) (int, []byte) {
	t.Helper()
	w := httptest.NewRecorder()
	r := httptest.NewRequest(method, path, bytes.NewReader(body))
	r.Header.Set("Content-Type", contentType)
	h.ServeHTTP(w, r)
	return w.Code, w.Body.Bytes()
}

// From the recording to the channel: a voice is created, tested in the editor,
// made ahead for a watched channel and heard over the scene.
func TestStremioNarratorSpeaksOnAir(t *testing.T) {
	if _, err := exec.LookPath("ffmpeg"); err != nil {
		t.Skip("ffmpeg is not installed")
	}
	var calls atomic.Int32
	hold := make(chan struct{})
	t.Setenv("ETHER_NARRATOR_URL", fakeVoiceService(t, &calls, hold).URL)
	var upcoming atomic.Pointer[[]core.ClipRequest]
	s := testService(t, Options{FFmpeg: func() string { return "ffmpeg" }, Narrations: func(context.Context) []core.ClipRequest {
		if list := upcoming.Load(); list != nil {
			return *list
		}
		return nil
	}})
	h := s.Handler()

	upload := func(samples int) (int, []byte) {
		var b bytes.Buffer
		form := mimeparts.NewWriter(&b)
		_ = form.WriteField("name", " Minha  voz ")
		_ = form.WriteField("transcript", "Uma frase gravada.")
		file, _ := form.CreateFormFile("file", "voz.wav")
		pcm := constant(3000, samples)
		_, _ = file.Write(append(wavHeader(len(pcm), voiceRate, 2), pcm...))
		form.Close()
		return call(t, h, "POST", "/narrator/voices", form.FormDataContentType(), b.Bytes())
	}
	if code, _ := upload(voiceRate); code != http.StatusBadRequest {
		t.Errorf("a one-second recording: %d", code)
	}
	if code, _ := upload(40 * voiceRate); code != http.StatusBadRequest {
		t.Errorf("a forty-second recording: %d", code)
	}
	code, b := upload(6 * voiceRate)
	var voice NarratorVoice
	if code != http.StatusOK || json.Unmarshal(b, &voice) != nil || voice.Name != "Minha voz" || voice.DurationMS < 5900 || voice.DurationMS > 6100 {
		t.Fatalf("new voice: %d %s", code, b)
	}
	if code, b = call(t, h, "GET", "/narrator/voices/"+voice.ID+"/audio", "", nil); code != http.StatusOK || binary.LittleEndian.Uint32(b[24:]) != voiceSampleRate {
		t.Errorf("the recording: %d, %d bytes", code, len(b))
	}
	if code, b = call(t, h, "GET", "/narrator", "", nil); code != http.StatusOK || !strings.Contains(string(b), `"state":"ready"`) || !strings.Contains(string(b), voice.ID) {
		t.Errorf("overview: %d %s", code, b)
	}

	// The test button, with its progress.
	narration := SceneNarration{Text: "Agora, {next.title}. Depois, {later.title}.", VoiceID: voice.ID, Mood: "joy", Intensity: "normal", At: 1, Duck: .3, Seed: 42}
	ask, _ := json.Marshal(map[string]any{"text": narration.Text, "voiceId": voice.ID, "mood": "joy", "intensity": "normal", "seed": 42, "now": "Lizzie", "next": "Grachi", "later": "Kim Possible"})
	code, b = call(t, h, "POST", "/narrator/tests", "application/json", ask)
	var test speech
	if code != http.StatusOK || json.Unmarshal(b, &test) != nil || test.Text != "Agora, Grachi. Depois, Kim Possible." {
		t.Fatalf("test: %d %s", code, b)
	}
	status := func() speech {
		var out speech
		_, b := call(t, h, "GET", "/narrator/tests/"+test.ID, "", nil)
		_ = json.Unmarshal(b, &out)
		return out
	}
	eventually(t, "the progress", func() bool { v := status(); return v.Status == "working" && v.Progress == 40 })
	close(hold)
	eventually(t, "the end of the test", func() bool {
		v := status()
		return v.Status == "done" && v.Progress == 100 && v.DurationMS > 950 && v.DurationMS < 1050
	})
	if code, b = call(t, h, "GET", "/narrator/tests/"+test.ID+"/audio", "", nil); code != http.StatusOK || string(b[:4]) != "RIFF" || len(b) < 44+voiceRate*4*9/10 {
		t.Errorf("the test's sound: %d, %d bytes", code, len(b))
	}
	if code, _ = call(t, h, "GET", "/narrator/tests/..%2F..%2Fsecret/audio", "", nil); code == http.StatusOK {
		t.Error("a made-up name was served")
	}

	// On air, with the names of this airing.
	look := cloneSeededLook(t, s, "narrated", "Narrated")
	for i := range look.Scenes {
		if look.Scenes[i].Role == "upnext" {
			look.Scenes[i].Narration = &narration
		}
	}
	look, err := s.SaveLook(t.Context(), look)
	if err != nil {
		t.Fatal(err)
	}
	request := core.ClipRequest{LookID: look.ID, Moment: "upnext", ChannelID: "c", Bind: map[string]string{"channel.name": "Canal", "slate.start": "1", "next.title": "Grachi", "later.title": "Raven"}, Art: map[string]string{}, Boundary: time.Now().Add(time.Minute)}
	if !s.Narrated(request) {
		t.Fatal("the scene has no voice")
	}
	BindNarration(request, "Lizzie", "Grachi", "Raven")
	open := func() *MomentStream {
		t.Helper()
		m, _, err := s.OpenMoment(t.Context(), request, 320, 180, 30, 1, false, nil)
		if err != nil {
			t.Fatal(err)
		}
		return m
	}
	late := open()
	if late.voice != nil {
		t.Error("a phrase nobody made is on air")
	}
	late.Close()
	before := calls.Load()
	upcoming.Store(&[]core.ClipRequest{request, request})
	s.narrator.poke()
	eventually(t, "the phrase for the channel", func() bool {
		sp, _, _, ok := s.speechFor(request)
		_, done := s.narrator.finished(sp.ID)
		return ok && done
	})
	if n := calls.Load() - before; n != 1 {
		t.Errorf("the phrase was made %d times", n)
	}
	m := open()
	defer m.Close()
	video := make([]byte, 320*180*3/2)
	loudest := map[int]int{} // in each second, away from its ends
	for tick := range 90 {
		audio, err := m.ReadFrame(video)
		if err != nil {
			t.Fatal(err)
		}
		if tick%30 < 5 || tick%30 > 25 {
			continue
		}
		for i := range len(audio) / 4 {
			loudest[tick/30] = max(loudest[tick/30], sampleAt(audio, i))
		}
	}
	if loudest[1] < 4000 || loudest[0] >= 4000 || loudest[2] >= 4000 {
		t.Errorf("the voice is not in its second: %v", loudest)
	}

	// The phrase is no part of the scene's movie.
	plain := look
	plain.Scenes = append([]StyleScene{}, look.Scenes...)
	for i := range plain.Scenes {
		plain.Scenes[i].Narration = nil
	}
	hash := func(l Look, names bool) string {
		s.mu.Lock()
		s.looks[l.ID] = l
		s.mu.Unlock()
		r := request
		if !names {
			r.Bind = map[string]string{"channel.name": "Canal", "slate.start": "1", "next.title": "Grachi", "later.title": "Raven"}
		}
		j, ok := s.planRaw(r)
		if !ok {
			t.Fatal("no scene")
		}
		return j.Hash
	}
	if hash(look, true) != hash(plain, false) {
		t.Error("the narration would render the scene again")
	}
}

func TestStremioNarratorKeepsItsVoices(t *testing.T) {
	dir := t.TempDir()
	o := Options{Dir: filepath.Join(dir, "cache"), AssetDir: filepath.Join(dir, "data", "assets"), Logger: slog.Default()}
	n := newNarrator(o, "")
	if n.configured() || n.overview(t.Context()).State != "off" {
		t.Error("without a service the narrator is off")
	}
	// A test nobody would answer must not wait in the queue.
	r := chi.NewRouter()
	(&Service{narrator: n}).narratorRoutes(r)
	if code, b := call(t, r, "POST", "/narrator/tests", "application/json", []byte("{}")); code != http.StatusBadRequest || !bytes.Contains(b, []byte("connected to this server")) {
		t.Errorf("test without a service: %d %s", code, b)
	}
	n.saved.Voices = []NarratorVoice{{ID: "v", Name: "Voz", Transcript: "Oi.", Digest: "d"}}
	if _, err := n.setPronunciations([]Pronunciation{{" Kim ", "Quim"}, {"kim", "Outro"}, {"", "x"}}); err != nil {
		t.Fatal(err)
	}
	again := newNarrator(o, "http://voz:8090/")
	if v, ok := again.voice("v"); !ok || v.Name != "Voz" || len(again.saved.Pronunciations) != 1 || again.url != "http://voz:8090" {
		t.Errorf("read back: %+v", again.saved)
	}
	one, err := again.speech("Kim", SceneNarration{VoiceID: "v", Mood: "joy", Intensity: "normal", Seed: 1})
	if err != nil || one.Text != "Quim" {
		t.Errorf("speech: %+v, %v", one, err)
	}
	for name, other := range map[string]SceneNarration{
		"mood": {VoiceID: "v", Mood: "sad", Intensity: "normal", Seed: 1}, "intensity": {VoiceID: "v", Mood: "joy", Intensity: "strong", Seed: 1}, "seed": {VoiceID: "v", Mood: "joy", Intensity: "normal", Seed: 2},
	} {
		if sp, err := again.speech("Kim", other); err != nil || sp.ID == one.ID {
			t.Errorf("another %s gives the same phrase (%v)", name, err)
		}
	}
	if _, err = again.speech("Kim", SceneNarration{VoiceID: "gone", Mood: "joy", Intensity: "normal"}); err == nil {
		t.Error("a deleted voice speaks")
	}
	if err = os.WriteFile(again.voicePath("v"), nil, 0o600); err != nil {
		t.Fatal(err)
	}
	if err = again.deleteVoice("v"); err != nil || again.deleteVoice("v") != ErrNotFound {
		t.Errorf("delete: %v", err)
	}
	path := filepath.Join(dir, "data", "narrator", "narrator.json")
	if err = os.WriteFile(path, []byte("{"), 0o600); err != nil {
		t.Fatal(err)
	}
	newNarrator(o, "")
	if _, err = os.Stat(path + ".damaged"); err != nil {
		t.Error("the damaged list was not kept")
	}
}

// Somebody waiting for a test goes ahead of what airs later, which is made
// again afterwards. A phrase that fails waits before it is tried again.
func TestStremioNarratorQueue(t *testing.T) {
	if _, err := exec.LookPath("ffmpeg"); err != nil {
		t.Skip("ffmpeg is not installed")
	}
	var calls atomic.Int32
	hold := make(chan struct{})
	dir := t.TempDir()
	n := newNarrator(Options{Dir: dir, AssetDir: filepath.Join(dir, "assets"), Logger: slog.Default()}, fakeVoiceService(t, &calls, hold).URL)
	n.saved.Voices = []NarratorVoice{{ID: "v", Name: "Voz", Transcript: "Uma frase gravada.", Digest: "d"}}
	if err := os.MkdirAll(n.dir, 0o750); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(n.voicePath("v"), []byte("RIFF"), 0o600); err != nil {
		t.Fatal(err)
	}
	want := SceneNarration{VoiceID: "v", Mood: "neutral", Intensity: "normal"}
	phrase := func(text string) speech {
		t.Helper()
		sp, err := n.speech(text, want)
		if err != nil {
			t.Fatal(err)
		}
		return sp
	}
	air, tested, broken := phrase("No ar."), phrase("Um teste."), phrase("Uma falha.")
	status := func(id string) string {
		v, _ := n.status(id)
		return v.Status
	}
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	go n.run(ctx, func(context.Context) []speech { return []speech{air, broken} })
	eventually(t, "the first phrase", func() bool { return status(air.ID) == "working" || status(broken.ID) == "working" })
	n.test(tested)
	eventually(t, "the test to go first", func() bool { return status(tested.ID) == "working" })
	close(hold)
	eventually(t, "every phrase", func() bool {
		return status(tested.ID) == "done" && status(air.ID) == "done" && status(broken.ID) == "error"
	})
	made := calls.Load()
	n.poke()
	time.Sleep(300 * time.Millisecond)
	if calls.Load() != made {
		t.Error("a failed phrase was tried again at once")
	}
}
