package api

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"time"

	"speak/backend/internal/score"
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
		if t, ok := findTopic(topics, r.PathValue("id")); ok {
			writeJSON(w, http.StatusOK, t)
			return
		}
		writeError(w, http.StatusNotFound, "topic not found")
	}
}

// ttsCacheVersion goes into the cache key; bump it when the Kokoro voice or model changes.
const ttsCacheVersion = "kokoro-v1|af_heart"

func questionAudio(d Deps) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		text, ok := findQuestion(d.Topics, r.PathValue("id"), r.PathValue("qid"))
		if !ok {
			writeError(w, http.StatusNotFound, "question not found")
			return
		}
		serveSpeech(w, r, d, text)
	}
}

// serveSpeech answers with the (cached) TTS audio for text.
func serveSpeech(w http.ResponseWriter, r *http.Request, d Deps, text string) {
	wav, hit, err := cachedSynth(r.Context(), d.Speech, d.CacheDir, text)
	if err != nil {
		d.Log.Error("speech audio failed", "err", err)
		writeError(w, http.StatusBadGateway, "speech synthesis failed")
		return
	}
	d.Log.Info("speech audio", "path", r.URL.Path, "cache_hit", hit)
	w.Header().Set("Content-Type", "audio/wav")
	w.Header().Set("Cache-Control", "max-age=86400")
	_, _ = w.Write(wav)
}

// Prewarm fills the TTS cache with every topic question and follow-up line, so each first play is instant.
// It returns how many texts it had to synthesize; it stops at the first speech error.
func Prewarm(ctx context.Context, d Deps) (int, error) {
	texts := append([]string{}, followUpLines...)
	for _, t := range d.Topics {
		for _, q := range t.Questions {
			texts = append(texts, q.Text)
		}
	}
	synthesized := 0
	for _, text := range texts {
		_, hit, err := cachedSynth(ctx, d.Speech, d.CacheDir, text)
		if err != nil {
			return synthesized, err
		}
		if !hit {
			synthesized++
		}
	}
	return synthesized, nil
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

func findQuestion(topics []topic.Topic, id, qid string) (string, bool) {
	t, _ := findTopic(topics, id)
	for _, q := range t.Questions {
		if q.ID == qid {
			return q.Text, true
		}
	}
	return "", false
}

// MaxAnswerS is the longest topic answer: the recorder stops at 40 s, plus slack for container timing.
const MaxAnswerS = 42.0

type answerResponse struct {
	QID        string           `json:"qid"`
	Transcript string           `json:"transcript"`
	DurationS  float64          `json:"durationS"`
	Features   score.Features   `json:"features"`
	TimingsMS  map[string]int64 `json:"timingsMs"`
}

// answerHandler: one spoken answer (multipart qid + audio) -> transcript and speaking features. No feedback here.
func answerHandler(d Deps) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		audio, ctype, ok := readAudio(w, r)
		if !ok {
			return
		}
		defer r.MultipartForm.RemoveAll()
		qid := r.FormValue("qid")
		if _, ok := findQuestion(d.Topics, r.PathValue("id"), qid); !ok {
			writeError(w, http.StatusNotFound, "question not found")
			return
		}
		ctx, cancel := context.WithTimeout(r.Context(), talkTimeout)
		defer cancel()
		start := time.Now()
		tr, ok := transcribe(ctx, d, w, audio, ctype)
		asrMS := time.Since(start).Milliseconds()
		if !ok {
			return
		}
		if tr.DurationS > MaxAnswerS {
			writeError(w, http.StatusUnprocessableEntity, "answer longer than 40 seconds")
			return
		}
		if tr.Text == "" {
			writeError(w, http.StatusUnprocessableEntity, "no speech detected, please try again")
			return
		}
		words := make([]score.Word, len(tr.Words))
		for i, w := range tr.Words {
			words[i] = score.Word{Text: w.Word, Start: w.Start, End: w.End, Confidence: w.Confidence}
		}
		f := score.FromWords(words)
		res := answerResponse{QID: qid, Transcript: tr.Text, DurationS: tr.DurationS, Features: f,
			TimingsMS: map[string]int64{"asr": asrMS}}
		d.Log.Info("topic answer", "topic", r.PathValue("id"), "qid", qid, "asr_ms", asrMS,
			"duration_s", tr.DurationS, "words", f.Words, "wpm", f.WPM)
		writeJSON(w, http.StatusOK, res)
	}
}

// followUpLines are the examiner's scripted follow-ups, asked after a short main answer (the browser decides by
// recording length, so no transcript is needed). Real IELTS Part 1 examiners use the same kind of fixed prompts.
var followUpLines = []string{
	"Why is that?",
	"Can you tell me a bit more about that?",
	"Why do you think so?",
}

func listFollowUps(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, http.StatusOK, followUpLines)
}

func followUpAudio(d Deps) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		n, err := strconv.Atoi(r.PathValue("n"))
		if err != nil || n < 0 || n >= len(followUpLines) {
			writeError(w, http.StatusNotFound, "follow-up not found")
			return
		}
		serveSpeech(w, r, d, followUpLines[n])
	}
}
