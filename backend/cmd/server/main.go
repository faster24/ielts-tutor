package main

import (
	"log/slog"
	"net/http"
	"os"

	"speak/backend/internal/api"
	"speak/backend/internal/config"
	"speak/backend/internal/logging"
)

func main() {
	cfg := config.Load()
	log := logging.New(os.Stdout, cfg.LogLevel)
	slog.SetDefault(log)

	addr := ":" + cfg.Port
	log.Info("api listening", "addr", addr, "tts_url", cfg.TTSURL, "resources_dir", cfg.ResourcesDir)
	if err := http.ListenAndServe(addr, logging.Middleware(log, api.NewRouter())); err != nil {
		log.Error("server stopped", "err", err)
		os.Exit(1)
	}
}
