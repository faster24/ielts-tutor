package api

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"time"

	"speak/backend/internal/chat"
	"speak/backend/internal/reading"
	"speak/backend/internal/store"
)

// ReadingStore keeps submitted reading attempts.
type ReadingStore interface {
	SaveReadingAttempt(ctx context.Context, a store.ReadingAttempt) (int64, error)
	ReadingAttempts(ctx context.Context, testID string, limit int) ([]store.ReadingAttempt, error)
	ReadingAttempt(ctx context.Context, id int64) (store.ReadingAttempt, bool, error)
}

// ReadingTutor explains a wrong reading answer (internal/chat).
type ReadingTutor interface {
	ExplainWrong(ctx context.Context, it chat.ReadingItem, given, approach string) (string, error)
}

const (
	maxReadingBody    = 512 << 10 // answers + highlights/notes
	maxAnnotations    = 256 << 10
	maxReadingAnswer  = 200
	maxAttemptsListed = 500
	maxElapsedSec     = 24 * 3600
)

type readingSummary struct {
	ID            string  `json:"id"`
	Title         string  `json:"title"`
	Module        string  `json:"module"`
	Book          string  `json:"book"`
	QuestionCount int     `json:"questionCount"`
	TimeLimitSec  int     `json:"timeLimitSec"`
	Attempts      int     `json:"attempts"`
	BestBand      float64 `json:"bestBand"`
}

type readingTestOut struct {
	reading.Test
	TimeLimitSec int `json:"timeLimitSec"`
}

type submitRequest struct {
	Answers     map[string]string `json:"answers"`
	Mode        string            `json:"mode"` // exam | practice
	ElapsedSec  int               `json:"elapsedSec"`
	Overtime    bool              `json:"overtime"`
	Annotations json.RawMessage   `json:"annotations,omitempty"` // highlights + notes, kept for the review
}

// readingAttempt is what submit returns and what is saved (ID is filled from the row on read).
type readingAttempt struct {
	ID          int64             `json:"id"`
	TestID      string            `json:"testId"`
	TestTitle   string            `json:"testTitle"`
	Module      string            `json:"module"`
	Mode        string            `json:"mode"`
	ElapsedSec  int               `json:"elapsedSec"`
	Overtime    bool              `json:"overtime"`
	CreatedAt   time.Time         `json:"createdAt"`
	Answers     map[string]string `json:"answers"`
	Annotations json.RawMessage   `json:"annotations,omitempty"`
	Result      reading.Result    `json:"result"`
}

func listReadingTests(d Deps) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		best, count := map[string]float64{}, map[string]int{}
		if d.ReadingStore != nil {
			list, err := d.ReadingStore.ReadingAttempts(r.Context(), "", maxAttemptsListed)
			if err != nil {
				d.Log.Error("list reading attempts failed", "err", err)
			}
			for _, a := range list {
				count[a.TestID]++
				best[a.TestID] = max(best[a.TestID], a.Band)
			}
		}
		out := make([]readingSummary, len(d.Reading))
		for i, t := range d.Reading {
			out[i] = readingSummary{t.ID, t.Title, t.Module, t.Book, t.Count(), reading.TimeLimitSec, count[t.ID], best[t.ID]}
		}
		writeJSON(w, http.StatusOK, out)
	}
}

func getReadingTest(d Deps) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		t, ok := reading.Find(d.Reading, r.PathValue("id"))
		if !ok {
			writeError(w, http.StatusNotFound, "test not found")
			return
		}
		writeJSON(w, http.StatusOK, readingTestOut{t.Public(), reading.TimeLimitSec})
	}
}

var readingImageName = regexp.MustCompile(`^[a-z0-9-]+\.png$`)

func readingImage(d Deps) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		name := r.PathValue("name")
		if !readingImageName.MatchString(name) || d.ReadingDir == "" { // no slashes or dots: stays in img/
			writeError(w, http.StatusNotFound, "image not found")
			return
		}
		w.Header().Set("Cache-Control", "max-age=86400")
		http.ServeFile(w, r, filepath.Join(d.ReadingDir, "img", name))
	}
}

func submitReading(d Deps) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		t, ok := reading.Find(d.Reading, r.PathValue("id"))
		if !ok {
			writeError(w, http.StatusNotFound, "test not found")
			return
		}
		var req submitRequest
		if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, maxReadingBody)).Decode(&req); err != nil {
			var tooBig *http.MaxBytesError
			if errors.As(err, &tooBig) {
				writeError(w, http.StatusRequestEntityTooLarge, "submission too large")
				return
			}
			writeError(w, http.StatusBadRequest, "invalid JSON body")
			return
		}
		given, err := validateSubmit(req, t.Count())
		if err != nil {
			writeError(w, http.StatusUnprocessableEntity, err.Error())
			return
		}
		a := readingAttempt{
			TestID: t.ID, TestTitle: t.Title, Module: t.Module, Mode: req.Mode, ElapsedSec: req.ElapsedSec,
			Overtime: req.Overtime, CreatedAt: time.Now().UTC(), Answers: req.Answers, Annotations: req.Annotations,
			Result: reading.Grade(t, given),
		}
		if d.ReadingStore != nil {
			body, _ := json.Marshal(a)
			id, err := d.ReadingStore.SaveReadingAttempt(r.Context(), store.ReadingAttempt{
				TestID: t.ID, Band: a.Result.Band, Score: a.Result.Score, Total: a.Result.Total, CreatedAt: a.CreatedAt, Attempt: body})
			if err != nil { // still return the result: losing the review now would lose the learner's hour
				d.Log.Error("save reading attempt failed", "err", err, "test", t.ID)
			}
			a.ID = id
		}
		d.Log.Info("reading submitted", "test", t.ID, "score", a.Result.Score, "total", a.Result.Total, "band", a.Result.Band, "mode", a.Mode)
		writeJSON(w, http.StatusOK, a)
	}
}

func validateSubmit(req submitRequest, count int) (map[int]string, error) {
	if req.Mode != "exam" && req.Mode != "practice" {
		return nil, errors.New("mode must be exam or practice")
	}
	if req.ElapsedSec < 0 || req.ElapsedSec > maxElapsedSec {
		return nil, errors.New("elapsedSec out of range")
	}
	if len(req.Annotations) > maxAnnotations {
		return nil, errors.New("too many highlights and notes")
	}
	given := map[int]string{}
	for k, v := range req.Answers {
		n, err := strconv.Atoi(k)
		if err != nil || n < 1 || n > count {
			return nil, errors.New("unknown question " + strconv.Quote(k))
		}
		if len([]rune(v)) > maxReadingAnswer {
			return nil, errors.New("answer " + k + " is too long")
		}
		given[n] = strings.TrimSpace(v)
	}
	return given, nil
}

type attemptSummary struct {
	ID        int64     `json:"id"`
	TestID    string    `json:"testId"`
	TestTitle string    `json:"testTitle"`
	Band      float64   `json:"band"`
	Score     int       `json:"score"`
	Total     int       `json:"total"`
	CreatedAt time.Time `json:"createdAt"`
}

func listReadingAttempts(d Deps) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		out := []attemptSummary{}
		if d.ReadingStore == nil {
			writeJSON(w, http.StatusOK, out)
			return
		}
		list, err := d.ReadingStore.ReadingAttempts(r.Context(), r.URL.Query().Get("test"), maxAttemptsListed)
		if err != nil {
			d.Log.Error("list reading attempts failed", "err", err)
			writeError(w, http.StatusInternalServerError, "could not read saved attempts")
			return
		}
		for _, a := range list {
			t, _ := reading.Find(d.Reading, a.TestID)
			out = append(out, attemptSummary{a.ID, a.TestID, t.Title, a.Band, a.Score, a.Total, a.CreatedAt})
		}
		writeJSON(w, http.StatusOK, out)
	}
}

func getReadingAttempt(d Deps) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		a, ok := loadAttempt(w, r, d)
		if ok {
			writeJSON(w, http.StatusOK, a)
		}
	}
}

// loadAttempt reads attempt {id} and writes the error response itself when it cannot.
func loadAttempt(w http.ResponseWriter, r *http.Request, d Deps) (readingAttempt, bool) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil || d.ReadingStore == nil {
		writeError(w, http.StatusNotFound, "attempt not found")
		return readingAttempt{}, false
	}
	row, ok, err := d.ReadingStore.ReadingAttempt(r.Context(), id)
	if err != nil {
		d.Log.Error("get reading attempt failed", "err", err)
		writeError(w, http.StatusInternalServerError, "could not read saved attempt")
		return readingAttempt{}, false
	}
	if !ok {
		writeError(w, http.StatusNotFound, "attempt not found")
		return readingAttempt{}, false
	}
	var a readingAttempt
	if err := json.Unmarshal(row.Attempt, &a); err != nil {
		d.Log.Error("saved reading attempt is corrupt", "err", err, "id", id)
		writeError(w, http.StatusInternalServerError, "could not read saved attempt")
		return readingAttempt{}, false
	}
	a.ID = row.ID
	return a, true
}

// explainReading asks Claude why the learner's answer to question {n} of attempt {id} is wrong.
func explainReading(d Deps) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if d.ReadingTutor == nil {
			writeError(w, http.StatusServiceUnavailable, "explanations are not available")
			return
		}
		a, ok := loadAttempt(w, r, d)
		if !ok {
			return
		}
		n, err := strconv.Atoi(r.PathValue("n"))
		t, found := reading.Find(d.Reading, a.TestID)
		qc, inTest := t.QuestionContext(n)
		if err != nil || !found || !inTest {
			writeError(w, http.StatusNotFound, "question not found")
			return
		}
		var given, approach string
		for _, m := range a.Result.Marks {
			if m.N == n {
				given = m.Given
			}
		}
		if e, ok := t.Explain[n]; ok {
			approach = e.Approach
		}
		ctx, cancel := context.WithTimeout(r.Context(), talkTimeout)
		defer cancel()
		text, err := d.ReadingTutor.ExplainWrong(ctx, chat.ReadingItem{Passage: qc.Passage, Question: qc.Question, Answer: qc.Answer}, given, approach)
		if err != nil {
			d.Log.Error("reading explain failed", "err", err, "attempt", a.ID, "n", n)
			writeError(w, http.StatusBadGateway, "could not get an explanation, please try again")
			return
		}
		writeJSON(w, http.StatusOK, map[string]string{"explanation": text})
	}
}
