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
		audio, ctype, ok := readAudio(w, r)
		if !ok {
			return
		}
		defer r.MultipartForm.RemoveAll()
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
		tr, ok := transcribe(ctx, d, w, audio, ctype)
		step("asr", start)
		if !ok {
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

// readAudio validates the multipart "audio" upload (size, type, non-empty). On failure it writes the error and returns ok=false.
// This is the trust boundary: only validated audio reaches the speech service.
func readAudio(w http.ResponseWriter, r *http.Request) (audio []byte, ctype string, ok bool) {
	r.Body = http.MaxBytesReader(w, r.Body, MaxUploadBytes+multipartMargin)
	if err := r.ParseMultipartForm(MaxUploadBytes + multipartMargin); err != nil {
		var mbe *http.MaxBytesError
		if errors.As(err, &mbe) {
			writeError(w, http.StatusRequestEntityTooLarge, "upload over 2 MB")
			return nil, "", false
		}
		writeError(w, http.StatusBadRequest, "expected multipart form with an audio file")
		return nil, "", false
	}
	file, hdr, err := r.FormFile("audio")
	if err != nil {
		_ = r.MultipartForm.RemoveAll()
		writeError(w, http.StatusBadRequest, "missing audio file")
		return nil, "", false
	}
	defer file.Close()
	fail := func(code int, msg string) ([]byte, string, bool) {
		_ = r.MultipartForm.RemoveAll()
		writeError(w, code, msg)
		return nil, "", false
	}
	ctype, _, _ = mime.ParseMediaType(hdr.Header.Get("Content-Type"))
	if !audioTypes[ctype] {
		return fail(http.StatusUnsupportedMediaType, "audio must be webm, ogg or wav")
	}
	audio, err = io.ReadAll(io.LimitReader(file, MaxUploadBytes+1))
	if err != nil {
		return fail(http.StatusBadRequest, "could not read audio")
	}
	if len(audio) > MaxUploadBytes {
		return fail(http.StatusRequestEntityTooLarge, "upload over 2 MB")
	}
	if len(audio) == 0 {
		return fail(http.StatusBadRequest, "empty audio")
	}
	return audio, ctype, true
}

// transcribe runs ASR and maps failures to HTTP errors: undecodable audio -> 422, service failure -> 502.
func transcribe(ctx context.Context, d Deps, w http.ResponseWriter, audio []byte, ctype string) (speech.Transcript, bool) {
	tr, err := d.Speech.Transcribe(ctx, audio, ctype)
	var se *speech.StatusError
	if errors.As(err, &se) && se.Code == http.StatusBadRequest {
		writeError(w, http.StatusUnprocessableEntity, "could not read the recording, please try again")
		return tr, false
	}
	if err != nil {
		d.Log.Error("transcribe failed", "err", err)
		writeError(w, http.StatusBadGateway, "speech recognition failed")
		return tr, false
	}
	return tr, true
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
