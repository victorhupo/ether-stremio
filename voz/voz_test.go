package main

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"
)

func wav(rate uint32, samples int) []byte {
	var b bytes.Buffer
	b.WriteString("RIFF")
	_ = binary.Write(&b, binary.LittleEndian, uint32(36+2*samples))
	b.WriteString("WAVEfmt ")
	for _, v := range []any{uint32(16), uint16(1), uint16(1), rate, 2 * rate, uint16(2), uint16(16)} {
		_ = binary.Write(&b, binary.LittleEndian, v)
	}
	b.WriteString("data")
	_ = binary.Write(&b, binary.LittleEndian, uint32(2*samples))
	b.Write(make([]byte, 2*samples))
	return b.Bytes()
}

// fakeEngine is a script in place of the engine: it gets the same arguments.
func fakeEngine(t *testing.T, script string) *speaker {
	t.Helper()
	dir := t.TempDir()
	path := filepath.Join(dir, "engine")
	if err := os.WriteFile(path, []byte("#!/bin/bash\n"+script), 0o755); err != nil {
		t.Fatal(err)
	}
	return &speaker{engine: path, home: dir, model: "/modelo", threads: 4}
}

func serve(t *testing.T, s *speaker) *httptest.Server {
	t.Helper()
	srv := httptest.NewServer(handler(&models{ready: true}, s))
	t.Cleanup(srv.Close)
	return srv
}

func ask(t *testing.T, url string, r request) (int, []event, string) {
	t.Helper()
	b, _ := json.Marshal(r)
	res, err := http.Post(url+"/speak", "application/json", bytes.NewReader(b))
	if err != nil {
		t.Fatal(err)
	}
	defer res.Body.Close()
	if res.StatusCode != http.StatusOK {
		var text bytes.Buffer
		_, _ = text.ReadFrom(res.Body)
		return res.StatusCode, nil, strings.TrimSpace(text.String())
	}
	var events []event
	for d := json.NewDecoder(res.Body); d.More(); {
		var e event
		if err = d.Decode(&e); err != nil {
			t.Fatal(err)
		}
		events = append(events, e)
	}
	return res.StatusCode, events, ""
}

func TestSpeakReportsProgressAndReturnsTheAudio(t *testing.T) {
	s := fakeEngine(t, `
printf '%s\n' "$@" > args
echo "Loading model" >&2
for n in 5 10 15 20; do printf '\r  Frame %d/250 (0.4s audio)...' $n >&2; sleep 0.05; done
echo >&2
for a; do [ "$previous" = -o ] && printf RIFF%060d 0 > "$a"; previous=$a; done
`)
	code, events, _ := ask(t, serve(t, s).URL, request{
		Text: "Agora, [sad] Grachi.\nDepois, As Visões da Raven.", Transcript: "Uma frase gravada.",
		Reference: wav(24000, 24000), Mood: "joy", Intensity: "normal", Seed: 42,
	})
	if code != http.StatusOK || len(events) < 5 {
		t.Fatalf("code %d, events %+v", code, events)
	}
	last := 0
	for _, e := range events {
		if e.Error != "" || e.Progress <= last {
			t.Fatalf("events %+v", events)
		}
		last = e.Progress
	}
	if end := events[len(events)-1]; end.Progress != 100 || !bytes.HasPrefix(end.Audio, []byte("RIFF")) {
		t.Errorf("last event %+v", end)
	}
	raw, err := os.ReadFile(filepath.Join(s.home, "args"))
	if err != nil {
		t.Fatal(err)
	}
	args := strings.Split(string(raw), "\n")
	for name, want := range map[string]string{
		"--text": "Agora, sad Grachi. Depois, As Visões da Raven.", "--ref-text": "Uma frase gravada.",
		"--ml-weight": "7", "--ml-steer": "presets/steer/emotion/ryan_joy.qlsteer", "--ml-range": "21-25", "--ml-decay": "0.985",
		"--seed": "42", "-j": "4", "-l": "Portuguese",
	} {
		if i := slices.Index(args, name); i < 0 || args[i+1] != want {
			t.Errorf("%s is missing or is not %q in %q", name, want, args)
		}
	}
}

func TestNeutralVoiceHasNoDirection(t *testing.T) {
	s := &speaker{threads: 4}
	r := request{Text: "Oi", Transcript: "Oi", Reference: wav(24000, 100), Mood: "neutral"}
	if err := r.check(); err != nil {
		t.Fatal(err)
	}
	if args := s.args(r, "a", "b"); slices.Contains(args, "--ml-steer") {
		t.Errorf("args %q", args)
	}
}

func TestSpeakRefusesBadRequests(t *testing.T) {
	s := fakeEngine(t, "exit 1\n")
	url := serve(t, s).URL
	good := request{Text: "Oi", Transcript: "Oi", Reference: wav(24000, 100)}
	for name, change := range map[string]func(*request){
		"no text":       func(r *request) { r.Text = " [] " },
		"long text":     func(r *request) { r.Text = strings.Repeat("a", 301) },
		"no transcript": func(r *request) { r.Transcript = "" },
		"wrong rate":    func(r *request) { r.Reference = wav(48000, 100) },
		"not a wav":     func(r *request) { r.Reference = []byte("hello") },
		"mood":          func(r *request) { r.Mood = "../joy" },
		"intensity":     func(r *request) { r.Intensity = "max" },
	} {
		r := good
		change(&r)
		if code, _, message := ask(t, url, r); code != http.StatusBadRequest {
			t.Errorf("%s: code %d %s", name, code, message)
		}
	}
	_, events, _ := ask(t, url, good)
	if len(events) != 1 || events[0].Error == "" {
		t.Errorf("a failing engine answered %+v", events)
	}
}

func TestLeavingStopsTheEngine(t *testing.T) {
	s := fakeEngine(t, "exec sleep 60\n")
	ctx, cancel := context.WithTimeout(t.Context(), 200*time.Millisecond)
	defer cancel()
	started := time.Now()
	if _, err := s.speak(ctx, request{Text: "Oi", Reference: wav(24000, 100)}, func(int) {}); err == nil || time.Since(started) > 10*time.Second {
		t.Errorf("error %v after %s", err, time.Since(started))
	}
}

func TestModelDownloadContinuesAndIsChecked(t *testing.T) {
	large := bytes.Repeat([]byte("model"), 1000)
	sum := sha256.Sum256(large)
	var ranges []string
	src := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/config.json" {
			fmt.Fprint(w, "{}")
			return
		}
		ranges = append(ranges, r.Header.Get("Range"))
		http.ServeContent(w, r, "", time.Time{}, bytes.NewReader(large))
	}))
	defer src.Close()
	m := &models{dir: t.TempDir(), base: src.URL + "/", files: []modelFile{
		{name: "config.json"}, {name: "sub/large", size: int64(len(large)), sum: hex.EncodeToString(sum[:])},
	}}
	if h := m.health(); h.State != "downloading" || h.Percent != 0 {
		t.Errorf("before: %+v", h)
	}
	if err := os.MkdirAll(filepath.Join(m.dir, "sub"), 0o755); err != nil {
		t.Fatal(err)
	}
	part := filepath.Join(m.dir, "sub", "large.part")
	if err := os.WriteFile(part, large[:1234], 0o644); err != nil {
		t.Fatal(err)
	}
	m.run(t.Context())
	if got, _ := os.ReadFile(filepath.Join(m.dir, "sub", "large")); !bytes.Equal(got, large) {
		t.Errorf("the file has %d bytes", len(got))
	}
	if h := m.health(); h.State != "ready" || h.Percent != 100 {
		t.Errorf("after: %+v", h)
	}
	if len(ranges) != 1 || ranges[0] != "bytes=1234-" {
		t.Errorf("ranges %q", ranges)
	}
	// Nothing is downloaded again.
	if err := m.fetchAll(t.Context()); err != nil || len(ranges) != 1 || m.done != int64(len(large)) {
		t.Errorf("second run: %v, %q, %d", err, ranges, m.done)
	}
	// A damaged part is thrown away.
	m.dir = t.TempDir()
	if err := os.MkdirAll(filepath.Join(m.dir, "sub"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(m.dir, "sub", "large.part"), make([]byte, 100), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := m.fetchAll(t.Context()); err == nil {
		t.Error("a damaged file was accepted")
	}
	if err := m.fetchAll(t.Context()); err != nil {
		t.Error(err)
	}
}

func TestProgressNeverEndsEarly(t *testing.T) {
	last := 0
	for i := range 400 {
		p := progress(float64(i) / 100)
		if p < last || p > 99 {
			t.Fatalf("%d%% of the letters shows %d%%", i, p)
		}
		last = p
	}
}
