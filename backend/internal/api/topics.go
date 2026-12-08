package api

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"net/http"
	"os"
	"path/filepath"

	"speak/backend/internal/topic"
)

type topicSummary struct {
	ID            string `json:"id"`
	Title         string `json:"title"`
	QuestionCount int    `json:"questionCount"`
}

func listTopics(topics []topic.Topic) http.HandlerFunc {
	list := make([]topicSummary, len(topics))
	for i, t := range topics {
		list[i] = topicSummary{t.ID, t.Title, len(t.Questions)}
	}
	return func(w http.ResponseWriter, _ *http.Request) { writeJSON(w, http.StatusOK, list) }
}

func getTopic(topics []topic.Topic) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		for _, t := range topics {
			if t.ID == r.PathValue("id") {
				writeJSON(w, http.StatusOK, t)
				return
			}
		}
		writeError(w, http.StatusNotFound, "topic not found")
	}
}

// ttsCacheVersion goes into the cache key; bump it when the Kokoro voice or model changes.
const ttsCacheVersion = "kokoro-v1|af_heart"

func questionAudio(d Deps) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var text string
		for _, t := range d.Topics {
			if t.ID != r.PathValue("id") {
				continue
			}
			for _, q := range t.Questions {
				if q.ID == r.PathValue("qid") {
					text = q.Text
				}
			}
		}
		if text == "" {
			writeError(w, http.StatusNotFound, "question not found")
			return
		}
		wav, hit, err := cachedSynth(r.Context(), d.Speech, d.CacheDir, text)
		if err != nil {
			d.Log.Error("question audio failed", "err", err)
			writeError(w, http.StatusBadGateway, "speech synthesis failed")
			return
		}
		d.Log.Info("question audio", "topic", r.PathValue("id"), "qid", r.PathValue("qid"), "cache_hit", hit)
		w.Header().Set("Content-Type", "audio/wav")
		w.Header().Set("Cache-Control", "max-age=86400")
		_, _ = w.Write(wav)
	}
}

// cachedSynth returns TTS audio for text from dir, synthesizing and storing it on a miss.
func cachedSynth(ctx context.Context, s Speech, dir, text string) (wav []byte, hit bool, err error) {
	sum := sha256.Sum256([]byte(ttsCacheVersion + "|" + text))
	path := filepath.Join(dir, hex.EncodeToString(sum[:])+".wav")
	if wav, err := os.ReadFile(path); err == nil {
		return wav, true, nil
	}
	if wav, err = s.Synthesize(ctx, text); err != nil {
		return nil, false, err
	}
	// Write to a temp file then rename, so a concurrent reader never sees a partial file.
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return wav, false, nil // cache is best effort: still serve the audio
	}
	if tmp, err := os.CreateTemp(dir, "*.tmp"); err == nil {
		_, werr := tmp.Write(wav)
		cerr := tmp.Close()
		if werr != nil || cerr != nil || os.Rename(tmp.Name(), path) != nil {
			_ = os.Remove(tmp.Name())
		}
	}
	return wav, false, nil
}
