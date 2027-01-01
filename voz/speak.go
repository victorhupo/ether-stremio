package main

import (
	"bufio"
	"bytes"
	"context"
	"encoding/binary"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"math"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"sync"
	"time"
	"unicode"
	"unicode/utf8"
)

const (
	maxText       = 300
	maxTranscript = 1000
	maxSeconds    = 20
	maxReference  = 31 * 48000 // 31 seconds at 24 kHz, 16-bit mono
	maxBody       = 3 << 20
)

// mood is a direction the engine pushes the voice to. The ceilings are the
// strongest dose that still sounds clean.
type mood struct {
	ceiling float64
	decay   float64
}

var moods = map[string]mood{
	"joy":         {10, .985},
	"sad":         {12, .985},
	"ang":         {8, .985},
	"fear":        {6, .985},
	"surprise":    {6, .985},
	"disgust":     {10, .985},
	"awe":         {10, .985},
	"nostalgia":   {10, .985},
	"contempt":    {10, .988},
	"disapproval": {10, .985},
	"remorse":     {10, .985},
	"outrage":     {8, .985},
	"despair":     {10, .985},
}

var intensities = map[string]float64{"light": .45, "normal": .7, "strong": 1}

func moodFile(name string) string {
	return "presets/steer/emotion/ryan_" + name + ".qlsteer"
}

type request struct {
	Text       string `json:"text"`
	Reference  []byte `json:"reference"` // 24 kHz mono WAV
	Transcript string `json:"transcript"`
	Mood       string `json:"mood"` // empty or "neutral": the voice as recorded
	Intensity  string `json:"intensity"`
	Seed       uint32 `json:"seed"`
}

// event is one line of the answer: many with progress, the last with the audio
// (a WAV) or an error.
type event struct {
	Progress int    `json:"progress,omitempty"`
	Audio    []byte `json:"audio,omitempty"`
	Error    string `json:"error,omitempty"`
}

func (r *request) check() error {
	r.Text, r.Transcript = plain(r.Text), plain(r.Transcript)
	switch {
	case r.Text == "" || utf8.RuneCountInString(r.Text) > maxText:
		return fmt.Errorf("text: use 1 to %d letters", maxText)
	case r.Transcript == "" || utf8.RuneCountInString(r.Transcript) > maxTranscript:
		return fmt.Errorf("transcript: use 1 to %d letters", maxTranscript)
	}
	if r.Mood == "neutral" {
		r.Mood = ""
	}
	if _, ok := moods[r.Mood]; r.Mood != "" && !ok {
		return errors.New("mood: unknown")
	}
	if r.Intensity == "" {
		r.Intensity = "normal"
	}
	if _, ok := intensities[r.Intensity]; !ok {
		return errors.New("intensity: unknown")
	}
	return checkWAV(r.Reference)
}

// plain keeps what can be read aloud on one line. Brackets would be commands
// to the engine.
func plain(s string) string {
	s = strings.Map(func(c rune) rune {
		if c == '[' || c == ']' || c == utf8.RuneError || unicode.IsSpace(c) || unicode.IsControl(c) {
			return ' '
		}
		return c
	}, s)
	return strings.Join(strings.Fields(s), " ")
}

func checkWAV(b []byte) error {
	bad := errors.New("reference: send a 24 kHz, 16-bit mono WAV of up to 30 seconds")
	if len(b) < 44 || len(b) > maxReference || string(b[:4]) != "RIFF" || string(b[8:16]) != "WAVEfmt " {
		return bad
	}
	if binary.LittleEndian.Uint16(b[20:]) != 1 || binary.LittleEndian.Uint16(b[22:]) != 1 ||
		binary.LittleEndian.Uint32(b[24:]) != 24000 || binary.LittleEndian.Uint16(b[34:]) != 16 {
		return bad
	}
	return nil
}

type speaker struct {
	engine  string
	home    string
	model   string
	threads int

	once sync.Once
	turn chan struct{}

	mu      sync.Mutex
	prepare time.Duration // how long the last phrase took before its first sound
}

func (s *speaker) args(r request, reference, output string) []string {
	args := []string{
		"-d", s.model, "--ref-audio", reference, "--ref-text", r.Transcript, "-l", "Portuguese",
		"-T", "0.9", "-p", "0.95", "-k", "50", "-r", "1.05", "--seed", strconv.FormatUint(uint64(r.Seed), 10),
		"--max-duration", strconv.Itoa(maxSeconds), "-j", strconv.Itoa(s.threads), "--int8",
	}
	if m, ok := moods[r.Mood]; ok {
		args = append(args,
			"--ml-steer", moodFile(r.Mood),
			"--ml-weight", strconv.FormatFloat(math.Round(m.ceiling*intensities[r.Intensity]*100)/100, 'f', -1, 64),
			"--ml-range", "21-25",
			"--ml-decay", strconv.FormatFloat(m.decay, 'f', -1, 64))
	}
	return append(args, "--text", r.Text, "-o", output)
}

var frameLine = regexp.MustCompile(`Frame (\d+)/\d+`)

// speak makes one phrase and reports how far it is, from 1 to 99. Loading the
// model has no measure of its own, so its share follows the time it took before.
func (s *speaker) speak(ctx context.Context, r request, report func(int)) ([]byte, error) {
	s.once.Do(func() { s.turn = make(chan struct{}, 1) })
	select {
	case s.turn <- struct{}{}:
		defer func() { <-s.turn }()
	case <-ctx.Done():
		return nil, ctx.Err()
	}
	dir, err := os.MkdirTemp("", "voz-")
	if err != nil {
		return nil, err
	}
	defer os.RemoveAll(dir)
	reference, output := filepath.Join(dir, "voz.wav"), filepath.Join(dir, "fala.wav")
	if err = os.WriteFile(reference, r.Reference, 0o600); err != nil {
		return nil, err
	}
	ctx, cancel := context.WithTimeout(ctx, 10*time.Minute)
	defer cancel()
	cmd := exec.CommandContext(ctx, "nice", append([]string{"-n", "19", s.engine}, s.args(r, reference, output)...)...)
	cmd.Dir = s.home
	cmd.Env = append(os.Environ(), "OPENBLAS_NUM_THREADS="+strconv.Itoa(s.threads))
	messages, err := cmd.StderrPipe()
	if err != nil {
		return nil, err
	}
	s.mu.Lock()
	prepare := s.prepare
	s.mu.Unlock()
	if prepare == 0 {
		prepare = 28 * time.Second
	}
	started := time.Now()
	if err = cmd.Start(); err != nil {
		return nil, err
	}
	frames := make(chan int)
	var tail []string
	go func() {
		defer close(frames)
		lines := bufio.NewScanner(messages)
		lines.Buffer(make([]byte, 64<<10), 1<<20)
		lines.Split(splitLines)
		for lines.Scan() {
			line := strings.TrimSpace(lines.Text())
			if m := frameLine.FindStringSubmatch(line); m != nil {
				n, _ := strconv.Atoi(m[1])
				frames <- n
			} else if line != "" {
				tail = append(tail[max(0, len(tail)-9):], line)
			}
		}
		_, _ = io.Copy(io.Discard, messages)
	}()
	last := 0
	show := func(percent int) {
		if percent = max(1, min(99, percent)); percent > last {
			last = percent
			report(percent)
		}
	}
	// The engine makes 12.5 frames for each second of sound, and Portuguese
	// takes about one frame for each letter.
	expected := float64(max(12, utf8.RuneCountInString(r.Text)))
	clock := time.NewTicker(time.Second)
	defer clock.Stop()
	speaking := false
reading:
	for {
		select {
		case n, ok := <-frames:
			if !ok {
				break reading
			}
			if !speaking {
				speaking = true
				s.mu.Lock()
				s.prepare = time.Since(started)
				s.mu.Unlock()
			}
			show(progress(float64(n) / expected))
		case <-clock.C:
			if !speaking {
				show(int(50 * min(.96, time.Since(started).Seconds()/prepare.Seconds())))
			}
		}
	}
	if err = cmd.Wait(); err != nil {
		if ctx.Err() != nil {
			return nil, ctx.Err()
		}
		log.Printf("motor: %v\n%s", err, strings.Join(tail, "\n"))
		return nil, errors.New("the voice engine failed")
	}
	audio, err := os.ReadFile(output)
	if err != nil || len(audio) <= 44 {
		return nil, errors.New("the voice engine made no sound")
	}
	return audio, nil
}

// progress places the spoken share in the second half. A phrase longer than
// expected slows down near the end instead of standing still.
func progress(share float64) int {
	if share > .8 {
		share = 1 - .2*math.Exp(-(share-.8)/.2)
	}
	return 50 + int(49*share)
}

// splitLines also ends a line at a carriage return, which the engine uses to
// rewrite its progress.
func splitLines(data []byte, atEOF bool) (int, []byte, error) {
	if i := bytes.IndexAny(data, "\r\n"); i >= 0 {
		return i + 1, data[:i], nil
	}
	// The engine writes the progress without an end: take it as it comes.
	if atEOF && len(data) > 0 {
		return len(data), data, nil
	}
	if bytes.HasSuffix(data, []byte("audio)...")) {
		return len(data), data, nil
	}
	return 0, nil, nil
}

func handler(m *models, s *speaker) http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /health", func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(m.health())
	})
	mux.HandleFunc("POST /speak", func(w http.ResponseWriter, r *http.Request) {
		if h := m.health(); h.State != "ready" {
			http.Error(w, "the voice model is still downloading", http.StatusServiceUnavailable)
			return
		}
		var in request
		err := json.NewDecoder(http.MaxBytesReader(w, r.Body, maxBody)).Decode(&in)
		if err == nil {
			err = in.check()
		}
		if err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		w.Header().Set("Content-Type", "application/x-ndjson")
		out, flush := json.NewEncoder(w), http.NewResponseController(w)
		send := func(e event) {
			_ = out.Encode(e)
			_ = flush.Flush()
		}
		audio, err := s.speak(r.Context(), in, func(percent int) { send(event{Progress: percent}) })
		if err != nil {
			if r.Context().Err() == nil {
				send(event{Error: err.Error()})
			}
			return
		}
		send(event{Progress: 100, Audio: audio})
	})
	return mux
}
