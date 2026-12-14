// Package api holds HTTP handlers and the route table.
package api

import (
	"context"
	"encoding/json"
	"log/slog"
	"net/http"

	"speak/backend/internal/chat"
	"speak/backend/internal/reading"
	"speak/backend/internal/speech"
	"speak/backend/internal/store"
	"speak/backend/internal/topic"
)

// Speech is the speech service (TTS + ASR).
type Speech interface {
	Transcribe(ctx context.Context, audio []byte, contentType string) (speech.Transcript, error)
	Synthesize(ctx context.Context, text string) ([]byte, error)
}

// Chat produces the tutor's reply.
type Chat interface {
	Reply(ctx context.Context, history []chat.Turn, said string) (string, error)
	Score(ctx context.Context, answers []chat.ScoreAnswer) (chat.Assessment, error)
}

// Store keeps finished topic tests.
type Store interface {
	SaveSession(ctx context.Context, topicID string, overall float64, report []byte) (int64, error)
	Sessions(ctx context.Context, limit int) ([]store.Session, error)
	Session(ctx context.Context, id int64) (store.Session, bool, error)
}

type Deps struct {
	Speech   Speech
	Chat     Chat
	Topics   []topic.Topic
	CacheDir string // TTS audio cache (data/cache)
	Store    Store
	Log      *slog.Logger

	Reading      []reading.Test
	ReadingDir   string // resources/reading (figure images in img/)
	ReadingStore ReadingStore
	ReadingTutor ReadingTutor // "Ask more" in the review; nil = 503
}

func NewRouter(d Deps) http.Handler {
	if d.Log == nil {
		d.Log = slog.Default()
	}
	mux := http.NewServeMux()
	mux.HandleFunc("GET /api/health", health)
	mux.Handle("POST /api/talk", talkHandler(d))
	mux.HandleFunc("GET /api/topics", listTopics(d.Topics))
	mux.HandleFunc("GET /api/topics/{id}", getTopic(d.Topics))
	mux.HandleFunc("GET /api/topics/{id}/questions/{qid}/audio", questionAudio(d))
	mux.HandleFunc("POST /api/topics/{id}/answers", answerHandler(d))
	mux.HandleFunc("GET /api/followups", listFollowUps)
	mux.HandleFunc("GET /api/followups/{n}/audio", followUpAudio(d))
	mux.HandleFunc("POST /api/topics/{id}/score", scoreHandler(d))
	mux.HandleFunc("GET /api/sessions", listSessions(d))
	mux.HandleFunc("GET /api/sessions/{id}", getSession(d))
	mux.HandleFunc("GET /api/reading/tests", listReadingTests(d))
	mux.HandleFunc("GET /api/reading/tests/{id}", getReadingTest(d))
	mux.HandleFunc("POST /api/reading/tests/{id}/submit", submitReading(d))
	mux.HandleFunc("GET /api/reading/img/{name}", readingImage(d))
	mux.HandleFunc("GET /api/reading/attempts", listReadingAttempts(d))
	mux.HandleFunc("GET /api/reading/attempts/{id}", getReadingAttempt(d))
	mux.HandleFunc("POST /api/reading/attempts/{id}/questions/{n}/explain", explainReading(d))
	return mux
}

func health(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

func writeError(w http.ResponseWriter, status int, msg string) {
	writeJSON(w, status, map[string]string{"error": msg})
}
