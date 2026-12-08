// Package config reads runtime settings from environment variables.
package config

import "os"

type Config struct {
	Port         string // HTTP port for the API server
	ResourcesDir string // root of our prepared lessons and voice packs
	SpeechURL    string // base URL of the speech service (TTS + ASR)
	ClaudeBin    string // Claude Code CLI used for tutor replies
	ClaudeModel  string // model alias passed to the CLI (tutor replies, follow-ups)
	ScoreModel   string // model alias for band scoring
	LogLevel     string // debug|info|warn|error
	CacheDir     string // TTS audio cache
	DBPath       string // SQLite file for saved topic tests
}

func Load() Config {
	return Config{
		Port:         env("PORT", "8080"),
		ResourcesDir: env("RESOURCES_DIR", "../resources"),
		SpeechURL:    env("SPEECH_URL", "http://127.0.0.1:8001"),
		ClaudeBin:    env("CLAUDE_BIN", "claude"),
		ClaudeModel:  env("CLAUDE_MODEL", "haiku"),
		ScoreModel:   env("CLAUDE_SCORE_MODEL", "sonnet"),
		LogLevel:     env("LOG_LEVEL", "info"),
		CacheDir:     env("CACHE_DIR", "../data/cache"),
		DBPath:       env("DB_PATH", "../data/speak.db"),
	}
}

func env(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}
