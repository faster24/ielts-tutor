package api

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"io"
	"mime"
	"net/http"
	"time"

	"speak/backend/internal/chat"
	"speak/backend/internal/speech"
)

const (
	MaxUploadBytes  = 2 << 20 // 2 MB of audio
	MaxDurationS    = 15.0
	maxTurnChars    = 500
	talkTimeout     = 90 * time.Second
	multipartMargin = 64 << 10 // form fields + headers around the audio part
)

var audioTypes = map[string]bool{"audio/webm": true, "audio/ogg": true, "audio/wav": true, "audio/x-wav": true}

type talkResponse struct {
	Transcript string           `json:"transcript"`
	Reply      string           `json:"reply"`
	Audio      string           `json:"audio"` // base64 WAV
	AudioType  string           `json:"audioType"`
	TimingsMS  map[string]int64 `json:"timingsMs"`
}

// talkHandler: learner audio -> transcript (ASR) -> tutor reply (Claude) -> reply audio (TTS).
// Upload validation here is the trust boundary; only validated audio reaches the speech service.
func talkHandler(d Deps) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		r.Body = http.MaxBytesReader(w, r.Body, MaxUploadBytes+multipartMargin)
		if err := r.ParseMultipartForm(MaxUploadBytes + multipartMargin); err != nil {
			var mbe *http.MaxBytesError
			if errors.As(err, &mbe) {
				writeError(w, http.StatusRequestEntityTooLarge, "upload over 2 MB")
				return
			}
			writeError(w, http.StatusBadRequest, "expected multipart form with an audio file")
			return
		}
		defer r.MultipartForm.RemoveAll()

		file, hdr, err := r.FormFile("audio")
		if err != nil {
			writeError(w, http.StatusBadRequest, "missing audio file")
			return
		}
		defer file.Close()
		ctype, _, _ := mime.ParseMediaType(hdr.Header.Get("Content-Type"))
		if !audioTypes[ctype] {
			writeError(w, http.StatusUnsupportedMediaType, "audio must be webm, ogg or wav")
			return
		}
		audio, err := io.ReadAll(io.LimitReader(file, MaxUploadBytes+1))
		if err != nil {
			writeError(w, http.StatusBadRequest, "could not read audio")
			return
		}
		if len(audio) > MaxUploadBytes {
			writeError(w, http.StatusRequestEntityTooLarge, "upload over 2 MB")
			return
		}
		if len(audio) == 0 {
			writeError(w, http.StatusBadRequest, "empty audio")
			return
		}
		history, ok := parseHistory(r.FormValue("history"))
		if !ok {
			writeError(w, http.StatusBadRequest, "history must be a JSON array of {role: learner|tutor, text}")
			return
		}

		ctx, cancel := context.WithTimeout(r.Context(), talkTimeout)
		defer cancel()
		timings := map[string]int64{}
		step := func(name string, start time.Time) { timings[name] = time.Since(start).Milliseconds() }

		start := time.Now()
		tr, err := d.Speech.Transcribe(ctx, audio, ctype)
		step("asr", start)
		var se *speech.StatusError
		if errors.As(err, &se) && se.Code == http.StatusBadRequest {
			writeError(w, http.StatusUnprocessableEntity, "could not read the recording, please try again")
			return
		}
		if err != nil {
			d.Log.Error("transcribe failed", "err", err)
			writeError(w, http.StatusBadGateway, "speech recognition failed")
			return
		}
		if tr.DurationS > MaxDurationS {
			writeError(w, http.StatusUnprocessableEntity, "recording longer than 15 seconds")
			return
		}
		if tr.Text == "" {
			writeError(w, http.StatusUnprocessableEntity, "no speech detected, please try again")
			return
		}

		start = time.Now()
		reply, err := d.Chat.Reply(ctx, history, tr.Text)
		step("chat", start)
		if err != nil {
			d.Log.Error("chat failed", "err", err)
			writeError(w, http.StatusBadGateway, "tutor reply failed")
			return
		}

		start = time.Now()
		wav, err := d.Speech.Synthesize(ctx, reply)
		step("tts", start)
		if err != nil {
			d.Log.Error("synthesize failed", "err", err)
			writeError(w, http.StatusBadGateway, "speech synthesis failed")
			return
		}

		d.Log.Info("talk", "asr_ms", timings["asr"], "chat_ms", timings["chat"], "tts_ms", timings["tts"],
			"audio_bytes", len(audio), "duration_s", tr.DurationS)
		// shortcut: reply audio inlined as base64 (~1.3x size); move to a cached URL if replies get long.
		writeJSON(w, http.StatusOK, talkResponse{
			Transcript: tr.Text, Reply: reply, Audio: base64.StdEncoding.EncodeToString(wav),
			AudioType: "audio/wav", TimingsMS: timings,
		})
	})
}

func parseHistory(raw string) ([]chat.Turn, bool) {
	if raw == "" {
		return nil, true
	}
	var h []chat.Turn
	if err := json.Unmarshal([]byte(raw), &h); err != nil {
		return nil, false
	}
	for _, t := range h {
		if (t.Role != "learner" && t.Role != "tutor") || len(t.Text) > maxTurnChars {
			return nil, false
		}
	}
	return h, true
}
