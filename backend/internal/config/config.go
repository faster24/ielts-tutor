// Package config reads runtime settings from environment variables.
package config

import "os"

type Config struct {
	Port         string // HTTP port for the API server
	ResourcesDir string // root of our prepared lessons and voice packs
	TTSURL       string // base URL of the Kokoro TTS service
	LogLevel     string // debug|info|warn|error
}

func Load() Config {
	return Config{
		Port:         env("PORT", "8080"),
		ResourcesDir: env("RESOURCES_DIR", "../resources"),
		TTSURL:       env("TTS_URL", "http://127.0.0.1:8001"),
		LogLevel:     env("LOG_LEVEL", "info"),
	}
}

func env(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}
