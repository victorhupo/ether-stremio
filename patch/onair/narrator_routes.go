package onair

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"time"

	"github.com/braedonsaunders/ether/internal/onair/scene"
	"github.com/go-chi/chi/v5"
)

// narratorStatus is the whole narrator for the console.
type narratorStatus struct {
	// State is off without a voice service, or downloading, ready or error.
	State          string          `json:"state"`
	Percent        int             `json:"percent"`
	Voices         []NarratorVoice `json:"voices"`
	Pronunciations []Pronunciation `json:"pronunciations"`
}

func (n *narrator) overview(ctx context.Context) narratorStatus {
	n.mu.Lock()
	out := narratorStatus{State: "off", Voices: append([]NarratorVoice{}, n.saved.Voices...), Pronunciations: append([]Pronunciation{}, n.saved.Pronunciations...)}
	n.mu.Unlock()
	if !n.configured() {
		return out
	}
	out.State = "error"
	ctx, cancel := context.WithTimeout(ctx, 3*time.Second)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, n.url+"/health", nil)
	if err != nil {
		return out
	}
	res, err := n.client.Do(req)
	if err != nil {
		return out
	}
	defer res.Body.Close()
	var health struct {
		State   string `json:"state"`
		Percent int    `json:"percent"`
	}
	if json.NewDecoder(res.Body).Decode(&health) == nil && (health.State == "ready" || health.State == "downloading") {
		out.State, out.Percent = health.State, health.Percent
	}
	return out
}

// narratorRoutes serves the voices, the pronunciations and the test button. It
// is mounted inside Handler, behind the owner's login.
func (s *Service) narratorRoutes(r chi.Router) {
	n := s.narrator
	r.Get("/narrator", func(w http.ResponseWriter, r *http.Request) { result(w, n.overview(r.Context()), nil) })
	r.Post("/narrator/voices", func(w http.ResponseWriter, r *http.Request) {
		if !multipart(w, r, narratorUpload) {
			return
		}
		defer r.MultipartForm.RemoveAll()
		file, _, err := r.FormFile("file")
		if err != nil {
			result(w, nil, err)
			return
		}
		defer file.Close()
		v, err := n.addVoice(r.Context(), r.FormValue("name"), r.FormValue("transcript"), file)
		result(w, v, err)
	})
	r.Put("/narrator/voices/{id}", func(w http.ResponseWriter, r *http.Request) {
		var in struct {
			Name       string `json:"name"`
			Transcript string `json:"transcript"`
		}
		if !body(w, r, &in) {
			return
		}
		v, err := n.editVoice(chi.URLParam(r, "id"), in.Name, in.Transcript)
		result(w, v, err)
	})
	r.Delete("/narrator/voices/{id}", func(w http.ResponseWriter, r *http.Request) {
		result(w, nil, n.deleteVoice(chi.URLParam(r, "id")))
	})
	r.Get("/narrator/voices/{id}/audio", func(w http.ResponseWriter, r *http.Request) {
		v, ok := n.voice(chi.URLParam(r, "id"))
		if !ok {
			result(w, nil, ErrNotFound)
			return
		}
		w.Header().Set("Content-Type", "audio/wav")
		w.Header().Set("Cache-Control", "private, no-store")
		http.ServeFile(w, r, n.voicePath(v.ID))
	})
	r.Put("/narrator/pronunciations", func(w http.ResponseWriter, r *http.Request) {
		var in []Pronunciation
		if !body(w, r, &in) {
			return
		}
		list, err := n.setPronunciations(in)
		result(w, list, err)
	})
	r.Post("/narrator/tests", func(w http.ResponseWriter, r *http.Request) {
		if !n.configured() {
			result(w, nil, errors.New("The voice service isn't connected to this server yet."))
			return
		}
		var in struct {
			scene.Narration
			narrationNames
			Channel string `json:"channel"`
		}
		if !body(w, r, &in) {
			return
		}
		sp, err := n.speech(in.phrase(in.Text, in.Channel), in.Narration)
		if err != nil {
			result(w, nil, err)
			return
		}
		result(w, n.test(sp), nil)
	})
	r.Get("/narrator/tests/{id}", func(w http.ResponseWriter, r *http.Request) {
		v, err := n.status(chi.URLParam(r, "id"))
		result(w, v, err)
	})
	r.Delete("/narrator/tests/{id}", func(w http.ResponseWriter, r *http.Request) {
		n.drop(chi.URLParam(r, "id"))
		result(w, nil, nil)
	})
	r.Get("/narrator/tests/{id}/audio", func(w http.ResponseWriter, r *http.Request) {
		pcm, ok := n.sound(chi.URLParam(r, "id"))
		if !ok {
			result(w, nil, ErrNotFound)
			return
		}
		w.Header().Set("Content-Type", "audio/wav")
		w.Header().Set("Cache-Control", "private, no-store")
		http.ServeContent(w, r, "", time.Time{}, bytes.NewReader(append(wavHeader(len(pcm), voiceRate, 2), pcm...)))
	})
}
