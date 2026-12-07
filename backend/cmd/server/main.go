package main

import (
	"log/slog"
	"net/http"
	"os"

	"speak/backend/internal/api"
	"speak/backend/internal/chat"
	"speak/backend/internal/config"
	"speak/backend/internal/logging"
	"speak/backend/internal/speech"
)

func main() {
	cfg := config.Load()
	log := logging.New(os.Stdout, cfg.LogLevel)
	slog.SetDefault(log)

	router := api.NewRouter(api.Deps{
		Speech: speech.New(cfg.SpeechURL),
		Chat:   chat.New(cfg.ClaudeBin, cfg.ClaudeModel),
		Log:    log,
	})
	addr := ":" + cfg.Port
	log.Info("api listening", "addr", addr, "speech_url", cfg.SpeechURL, "claude_model", cfg.ClaudeModel)
	if err := http.ListenAndServe(addr, logging.Middleware(log, router)); err != nil {
		log.Error("server stopped", "err", err)
		os.Exit(1)
	}
}
