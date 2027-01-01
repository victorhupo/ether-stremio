// Command voz reads short phrases aloud with a cloned voice, on the processor.
//
// It wraps the qwen_tts engine in two requests: GET /health and POST /speak.
// One phrase is made at a time. It has no password, so it must stay on the
// internal network it shares with Ether, without a published port.
package main

import (
	"context"
	"errors"
	"log"
	"net/http"
	"os"
	"os/signal"
	"strconv"
	"syscall"
	"time"
)

func main() {
	if len(os.Args) > 1 && os.Args[1] == "healthcheck" {
		os.Exit(healthcheck())
	}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	threads, err := strconv.Atoi(env("VOZ_THREADS", "4"))
	if err != nil || threads < 1 || threads > 64 {
		log.Fatal("VOZ_THREADS: use a number from 1 to 64")
	}
	models := &models{dir: env("VOZ_MODELO", "/modelo"), base: modelBase, files: modelFiles}
	speaker := &speaker{engine: env("VOZ_MOTOR", "/app/qwen_tts"), home: env("VOZ_PASTA", "/app"), model: models.dir, threads: threads}
	server := &http.Server{
		Addr:              ":8090",
		Handler:           handler(models, speaker),
		ReadHeaderTimeout: 10 * time.Second,
	}
	go models.run(ctx)
	go func() {
		<-ctx.Done()
		late, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		if server.Shutdown(late) != nil {
			server.Close()
		}
	}()
	if err := server.ListenAndServe(); !errors.Is(err, http.ErrServerClosed) {
		log.Fatal(err)
	}
}

func env(name, fallback string) string {
	if v := os.Getenv(name); v != "" {
		return v
	}
	return fallback
}

// healthcheck is what Docker runs: the service answers, even while it downloads.
func healthcheck() int {
	client := http.Client{Timeout: 5 * time.Second}
	res, err := client.Get("http://127.0.0.1:8090/health")
	if err != nil {
		return 1
	}
	res.Body.Close()
	if res.StatusCode != http.StatusOK {
		return 1
	}
	return 0
}
