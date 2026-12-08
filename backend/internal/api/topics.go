package api

import (
	"context"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"net/http"
	"os"
	"path/filepath"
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
		text, ok := findQuestion(d.Topics, r.PathValue("id"), r.PathValue("qid"))
		if !ok {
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

func findQuestion(topics []topic.Topic, id, qid string) (string, bool) {
	for _, t := range topics {
		if t.ID != id {
			continue
		}
		for _, q := range t.Questions {
			if q.ID == qid {
				return q.Text, true
			}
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
	FollowUp   *followUp        `json:"followUp,omitempty"`
	TimingsMS  map[string]int64 `json:"timingsMs"`
}

// followUp is one examiner question asked after a short answer.
type followUp struct {
	Text      string `json:"text"`
	Audio     string `json:"audio"` // base64 WAV
	AudioType string `json:"audioType"`
}

// answerHandler: one spoken answer (multipart qid + audio) -> transcript and speaking features. No feedback here.
// A short answer to a main question (form followUp != "1") also gets one examiner follow-up question with audio.
func answerHandler(d Deps) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		audio, ctype, ok := readAudio(w, r)
		if !ok {
			return
		}
		defer r.MultipartForm.RemoveAll()
		qid := r.FormValue("qid")
		question, ok := findQuestion(d.Topics, r.PathValue("id"), qid)
		if !ok {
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
		if f.Short() && r.FormValue("followUp") != "1" {
			start = time.Now()
			res.FollowUp = askFollowUp(ctx, d, question, tr.Text)
			res.TimingsMS["followUp"] = time.Since(start).Milliseconds()
		}
		d.Log.Info("topic answer", "topic", r.PathValue("id"), "qid", qid, "asr_ms", asrMS,
			"duration_s", tr.DurationS, "words", f.Words, "wpm", f.WPM, "follow_up", res.FollowUp != nil)
		writeJSON(w, http.StatusOK, res)
	}
}

// askFollowUp is best effort: on failure the answer still counts and the test moves on (nil).
func askFollowUp(ctx context.Context, d Deps, question, answer string) *followUp {
	text, err := d.Chat.FollowUp(ctx, question, answer)
	if err != nil {
		d.Log.Warn("follow-up failed", "err", err)
		return nil
	}
	wav, err := d.Speech.Synthesize(ctx, text)
	if err != nil {
		d.Log.Warn("follow-up audio failed", "err", err)
		return nil
	}
	return &followUp{Text: text, Audio: base64.StdEncoding.EncodeToString(wav), AudioType: "audio/wav"}
}
