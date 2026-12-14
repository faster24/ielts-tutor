package api

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	"speak/backend/internal/chat"
	"speak/backend/internal/reading"
	"speak/backend/internal/store"
)

var testReading = []reading.Test{{ID: "t1", Title: "Academic Test 1", Module: "academic", Parts: []reading.Part{{
	Title:      "Bees",
	Paragraphs: []reading.Paragraph{{Text: "Bees make honey."}},
	Groups: []reading.Group{{Kind: "tfng", Type: "choice", Range: [2]int{1, 2}, Rubric: "r",
		Options:   []reading.Option{{Key: "TRUE"}, {Key: "FALSE"}, {Key: "NOT GIVEN"}},
		Questions: []reading.Question{{N: 1, Text: "a", Answer: []string{"TRUE"}}, {N: 2, Text: "b", Answer: []string{"FALSE"}}}}},
}}, Explain: map[int]reading.Explanation{1: {Paragraph: 0, Quote: "make honey", Approach: "scan for honey"}}}}

func readingRouter(t *testing.T) (http.Handler, *store.Store, string) {
	db, err := store.Open(filepath.Join(t.TempDir(), "speak.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { db.Close() })
	dir := t.TempDir()
	os.MkdirAll(filepath.Join(dir, "img"), 0o755)
	os.WriteFile(filepath.Join(dir, "img", "t1-q1.png"), []byte("\x89PNG fake"), 0o644)
	os.WriteFile(filepath.Join(dir, "secret.json"), []byte("{}"), 0o644)
	h := NewRouter(Deps{Reading: testReading, ReadingDir: dir, ReadingStore: db, Log: slog.New(slog.NewTextHandler(io.Discard, nil))})
	return h, db, dir
}

func do(h http.Handler, method, path, body string) *httptest.ResponseRecorder {
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(method, path, strings.NewReader(body)))
	return rec
}

func TestReadingTestHidesAnswers(t *testing.T) {
	h, _, _ := readingRouter(t)
	rec := do(h, http.MethodGet, "/api/reading/tests/t1", "")
	if rec.Code != 200 || strings.Contains(rec.Body.String(), `"answer"`) || strings.Contains(rec.Body.String(), "scan for honey") {
		t.Fatalf("%d %s", rec.Code, rec.Body)
	}
	if !strings.Contains(rec.Body.String(), `"timeLimitSec":3600`) {
		t.Fatalf("no time limit: %s", rec.Body)
	}
	if do(h, http.MethodGet, "/api/reading/tests/nope", "").Code != 404 {
		t.Fatal("unknown test: want 404")
	}
}

func TestReadingSubmitSavesAndReviews(t *testing.T) {
	h, _, _ := readingRouter(t)
	rec := do(h, http.MethodPost, "/api/reading/tests/t1/submit",
		`{"answers":{"1":"true","2":"TRUE"},"mode":"exam","elapsedSec":1200,"annotations":{"highlights":[{"part":0,"paragraph":0,"start":0,"end":4,"color":"yellow"}]}}`)
	if rec.Code != 200 {
		t.Fatalf("submit %d %s", rec.Code, rec.Body)
	}
	var a readingAttempt
	json.Unmarshal(rec.Body.Bytes(), &a)
	if a.ID == 0 || a.Result.Score != 1 || a.Result.Total != 2 || !a.Result.Marks[0].Correct || a.Result.Marks[1].Correct {
		t.Fatalf("attempt %+v", a)
	}
	if a.Result.Marks[0].Explain == nil || a.Result.Marks[0].Explain.Approach != "scan for honey" {
		t.Fatal("review lacks the explanation")
	}
	rec = do(h, http.MethodGet, "/api/reading/attempts/"+strconv.FormatInt(a.ID, 10), "")
	var back readingAttempt
	json.Unmarshal(rec.Body.Bytes(), &back)
	if rec.Code != 200 || back.ID != a.ID || back.Result.Score != 1 || !strings.Contains(string(back.Annotations), "yellow") {
		t.Fatalf("get attempt %d %s", rec.Code, rec.Body)
	}
	rec = do(h, http.MethodGet, "/api/reading/attempts?test=t1", "")
	if rec.Code != 200 || !strings.Contains(rec.Body.String(), `"testTitle":"Academic Test 1"`) {
		t.Fatalf("list %d %s", rec.Code, rec.Body)
	}
	rec = do(h, http.MethodGet, "/api/reading/tests", "")
	if !strings.Contains(rec.Body.String(), `"attempts":1`) || !strings.Contains(rec.Body.String(), `"questionCount":2`) {
		t.Fatalf("summary %s", rec.Body)
	}
	if do(h, http.MethodGet, "/api/reading/attempts/999", "").Code != 404 || do(h, http.MethodGet, "/api/reading/attempts/x", "").Code != 404 {
		t.Fatal("missing attempt: want 404")
	}
}

func TestReadingSubmitRejections(t *testing.T) {
	h, _, _ := readingRouter(t)
	big := `{"mode":"exam","answers":{"1":"` + strings.Repeat("x", maxReadingBody) + `"}}`
	cases := map[string]struct {
		path, body string
		want       int
	}{
		"unknown test":     {"/api/reading/tests/nope/submit", `{"mode":"exam"}`, 404},
		"bad json":         {"/api/reading/tests/t1/submit", `{`, 400},
		"bad mode":         {"/api/reading/tests/t1/submit", `{"mode":"cheat"}`, 422},
		"unknown question": {"/api/reading/tests/t1/submit", `{"mode":"exam","answers":{"3":"x"}}`, 422},
		"not a number":     {"/api/reading/tests/t1/submit", `{"mode":"exam","answers":{"a":"x"}}`, 422},
		"long answer":      {"/api/reading/tests/t1/submit", `{"mode":"exam","answers":{"1":"` + strings.Repeat("x", 201) + `"}}`, 422},
		"negative time":    {"/api/reading/tests/t1/submit", `{"mode":"practice","elapsedSec":-1}`, 422},
		"too large":        {"/api/reading/tests/t1/submit", big, 413},
	}
	for name, c := range cases {
		if rec := do(h, http.MethodPost, c.path, c.body); rec.Code != c.want {
			t.Errorf("%s: got %d want %d (%s)", name, rec.Code, c.want, rec.Body)
		}
	}
}

func TestReadingImageStaysInFolder(t *testing.T) {
	h, _, _ := readingRouter(t)
	if rec := do(h, http.MethodGet, "/api/reading/img/t1-q1.png", ""); rec.Code != 200 {
		t.Fatalf("image %d", rec.Code)
	}
	for _, p := range []string{"/api/reading/img/..%2Fsecret.json", "/api/reading/img/secret.json", "/api/reading/img/nope.png"} {
		if rec := do(h, http.MethodGet, p, ""); rec.Code != 404 {
			t.Errorf("%s: got %d want 404", p, rec.Code)
		}
	}
}

type fakeTutor struct {
	given, approach string
	err             error
}

func (f *fakeTutor) ExplainWrong(_ context.Context, it chat.ReadingItem, given, approach string) (string, error) {
	f.given, f.approach = given, approach
	if !strings.Contains(it.Passage, "Bees make honey.") || !strings.Contains(it.Question, "Question 2") {
		return "", errors.New("missing context")
	}
	return "Because the passage says so.", f.err
}

func TestReadingExplainAsksTutor(t *testing.T) {
	db, err := store.Open(filepath.Join(t.TempDir(), "speak.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	tutor := &fakeTutor{}
	d := Deps{Reading: testReading, ReadingDir: t.TempDir(), ReadingStore: db, ReadingTutor: tutor, Log: slog.New(slog.NewTextHandler(io.Discard, nil))}
	h := NewRouter(d)
	rec := do(h, http.MethodPost, "/api/reading/tests/t1/submit", `{"answers":{"2":"TRUE"},"mode":"practice"}`)
	var a readingAttempt
	json.Unmarshal(rec.Body.Bytes(), &a)
	path := "/api/reading/attempts/" + strconv.FormatInt(a.ID, 10) + "/questions/"
	rec = do(h, http.MethodPost, path+"2/explain", "")
	if rec.Code != 200 || !strings.Contains(rec.Body.String(), "Because the passage") || tutor.given != "TRUE" {
		t.Fatalf("%d %s given=%q", rec.Code, rec.Body, tutor.given)
	}
	if do(h, http.MethodPost, path+"9/explain", "").Code != 404 {
		t.Fatal("unknown question: want 404")
	}
	tutor.err = errors.New("cli down")
	if do(h, http.MethodPost, path+"2/explain", "").Code != 502 {
		t.Fatal("tutor error: want 502")
	}
	d.ReadingTutor = nil
	if do(NewRouter(d), http.MethodPost, path+"2/explain", "").Code != 503 {
		t.Fatal("no tutor: want 503")
	}
}
