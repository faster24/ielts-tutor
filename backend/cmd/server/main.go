package main

import (
	"context"
	"log/slog"
	"net/http"
	"os"
	"path/filepath"
	"time"

	"speak/backend/internal/api"
	"speak/backend/internal/chat"
	"speak/backend/internal/config"
	"speak/backend/internal/logging"
	"speak/backend/internal/reading"
	"speak/backend/internal/speech"
	"speak/backend/internal/store"
	"speak/backend/internal/topic"
)

func main() {
	cfg := config.Load()
	log := logging.New(os.Stdout, cfg.LogLevel)
	slog.SetDefault(log)

	topics, err := topic.Load(filepath.Join(cfg.ResourcesDir, "topics"))
	if err != nil {
		log.Error("load topics", "err", err)
		os.Exit(1)
	}
	readingDir := filepath.Join(cfg.ResourcesDir, "reading")
	tests, err := reading.Load(readingDir) // no book files = no reading tests, not an error
	if err != nil {
		log.Error("load reading tests", "err", err)
		os.Exit(1)
	}
	db, err := store.Open(cfg.DBPath)
	if err != nil {
		log.Error("open database", "err", err, "path", cfg.DBPath)
		os.Exit(1)
	}
	defer db.Close()
	claude := chat.New(cfg.ClaudeBin, cfg.ClaudeModel, cfg.ScoreModel)
	deps := api.Deps{
		Speech:   speech.New(cfg.SpeechURL),
		Chat:     claude,
		Topics:   topics,
		CacheDir: cfg.CacheDir,
		Store:    db,
		Log:      log,

		Reading:      tests,
		ReadingDir:   readingDir,
		ReadingStore: db,
		ReadingTutor: claude,
	}
	router := api.NewRouter(deps)
	go func() { // fill the TTS cache in the background; the API serves meanwhile
		start := time.Now()
		n, err := api.Prewarm(context.Background(), deps)
		if err != nil {
			log.Warn("tts prewarm stopped", "err", err, "synthesized", n)
			return
		}
		log.Info("tts prewarm done", "synthesized", n, "ms", time.Since(start).Milliseconds())
	}()
	addr := ":" + cfg.Port
	log.Info("api listening", "addr", addr, "reading_tests", len(tests), "speech_url", cfg.SpeechURL, "claude_model", cfg.ClaudeModel, "score_model", cfg.ScoreModel)
	if err := http.ListenAndServe(addr, logging.Middleware(log, router)); err != nil {
		log.Error("server stopped", "err", err)
		os.Exit(1)
	}
}
