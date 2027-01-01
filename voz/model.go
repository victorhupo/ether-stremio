package main

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"sync"
	"time"
)

// The model is pinned: this revision is the one the voice was approved with.
const modelBase = "https://huggingface.co/Qwen/Qwen3-TTS-12Hz-1.7B-Base/resolve/fd4b254389122332181a7c3db7f27e918eec64e3/"

// modelFile is one file of the model. size and sum are known for the large ones.
type modelFile struct {
	name string
	size int64
	sum  string
}

var modelFiles = []modelFile{
	{name: "config.json"},
	{name: "generation_config.json"},
	{name: "tokenizer_config.json"},
	{name: "preprocessor_config.json"},
	{name: "vocab.json"},
	{name: "merges.txt"},
	{name: "speech_tokenizer/config.json"},
	{name: "speech_tokenizer/configuration.json"},
	{name: "speech_tokenizer/preprocessor_config.json"},
	{name: "speech_tokenizer/model.safetensors", size: 682293092, sum: "836b7b357f5ea43e889936a3709af68dfe3751881acefe4ecf0dbd30ba571258"},
	{name: "model.safetensors", size: 3857413744, sum: "38fc7fc51c5e776e840414b6fd443962e9411b9654888fd7913e4da643cb857c"},
}

// models downloads the model once, into a folder that outlives the container.
type models struct {
	dir   string
	base  string
	files []modelFile

	mu    sync.Mutex
	done  int64
	ready bool
	err   error
}

type health struct {
	State   string `json:"state"` // downloading, ready or error
	Percent int    `json:"percent"`
	Error   string `json:"error,omitempty"`
}

func (m *models) health() health {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.ready {
		return health{State: "ready", Percent: 100}
	}
	var total int64
	for _, f := range m.files {
		total += f.size
	}
	h := health{State: "downloading"}
	if total > 0 {
		h.Percent = int(min(99, m.done*100/total))
	}
	if m.err != nil {
		h.State, h.Error = "error", m.err.Error()
	}
	return h
}

// run keeps trying until the whole model is here. A half download continues
// from where it stopped.
func (m *models) run(ctx context.Context) {
	for {
		err := m.fetchAll(ctx)
		m.mu.Lock()
		m.ready, m.err = err == nil, err
		m.mu.Unlock()
		if err == nil {
			log.Print("modelo pronto")
			return
		}
		if ctx.Err() != nil {
			return
		}
		log.Printf("modelo: %v; nova tentativa em 30 segundos", err)
		select {
		case <-ctx.Done():
			return
		case <-time.After(30 * time.Second):
		}
	}
}

func (m *models) fetchAll(ctx context.Context) error {
	m.mu.Lock()
	m.done = 0
	m.mu.Unlock()
	for _, f := range m.files {
		if err := m.fetch(ctx, f); err != nil {
			return fmt.Errorf("%s: %w", f.name, err)
		}
	}
	return nil
}

func (m *models) add(n int64) {
	m.mu.Lock()
	m.done += n
	m.mu.Unlock()
}

// fetch brings one file. Only a complete, checked file gets its final name.
func (m *models) fetch(ctx context.Context, f modelFile) error {
	path := filepath.Join(m.dir, filepath.FromSlash(f.name))
	if info, err := os.Stat(path); err == nil && info.Size() > 0 && (f.size == 0 || info.Size() == f.size) {
		m.add(f.size)
		return nil
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	part := path + ".part"
	file, err := os.OpenFile(part, os.O_CREATE|os.O_RDWR, 0o644)
	if err != nil {
		return err
	}
	defer file.Close()
	// Hash what is already here, so that the rest continues the same sum.
	sum := sha256.New()
	have, err := io.Copy(sum, file)
	if err != nil {
		return err
	}
	if f.size == 0 || have > f.size {
		have = 0
		sum.Reset()
		if err = restart(file); err != nil {
			return err
		}
	}
	if f.size == 0 || have < f.size {
		req, err := http.NewRequestWithContext(ctx, http.MethodGet, m.base+f.name, nil)
		if err != nil {
			return err
		}
		if have > 0 {
			req.Header.Set("Range", fmt.Sprintf("bytes=%d-", have))
		}
		res, err := http.DefaultClient.Do(req)
		if err != nil {
			return err
		}
		defer res.Body.Close()
		switch {
		case res.StatusCode == http.StatusPartialContent && have > 0:
		case res.StatusCode == http.StatusOK:
			have = 0
			sum.Reset()
			if err = restart(file); err != nil {
				return err
			}
		default:
			return fmt.Errorf("resposta %s", res.Status)
		}
		m.add(have)
		n, err := io.Copy(io.MultiWriter(file, sum, counter(m.add)), res.Body)
		if err != nil {
			m.add(-have - n)
			return err
		}
		have += n
		if f.size == 0 && res.ContentLength > 0 && n != res.ContentLength {
			return fmt.Errorf("download incompleto")
		}
	} else {
		m.add(have)
	}
	if (f.size > 0 && have != f.size) || (f.sum != "" && hex.EncodeToString(sum.Sum(nil)) != f.sum) {
		m.add(-have)
		file.Close()
		os.Remove(part)
		return fmt.Errorf("o arquivo baixado veio diferente do esperado")
	}
	if err = file.Close(); err != nil {
		return err
	}
	return os.Rename(part, path)
}

func restart(file *os.File) error {
	if err := file.Truncate(0); err != nil {
		return err
	}
	_, err := file.Seek(0, io.SeekStart)
	return err
}

type counter func(int64)

func (c counter) Write(p []byte) (int, error) {
	c(int64(len(p)))
	return len(p), nil
}
