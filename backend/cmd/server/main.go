package main

import (
	"log/slog"
	"net/http"
	"os"
	"path/filepath"

	"speak/backend/internal/api"
	"speak/backend/internal/chat"
	"speak/backend/internal/config"
	"speak/backend/internal/logging"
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
	db, err := store.Open(cfg.DBPath)
	if err != nil {
		log.Error("open database", "err", err, "path", cfg.DBPath)
		os.Exit(1)
	}
	defer db.Close()
	claude := chat.New(cfg.ClaudeBin, cfg.ClaudeModel)
	claude.ScoreModel = cfg.ScoreModel
	router := api.NewRouter(api.Deps{
		Speech:   speech.New(cfg.SpeechURL),
		Chat:     chat.New(cfg.ClaudeBin, cfg.ClaudeModel),
		Topics:   topics,
		CacheDir: cfg.CacheDir,
		Store:    db,
		Log:      log,
	})
	addr := ":" + cfg.Port
	log.Info("api listening", "addr", addr, "speech_url", cfg.SpeechURL, "claude_model", cfg.ClaudeModel, "score_model", cfg.ScoreModel)
	if err := http.ListenAndServe(addr, logging.Middleware(log, router)); err != nil {
		log.Error("server stopped", "err", err)
		os.Exit(1)
	}
}
