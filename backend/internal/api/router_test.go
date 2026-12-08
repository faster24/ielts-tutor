package api

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"net/textproto"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	"speak/backend/internal/chat"
	"speak/backend/internal/speech"
	"speak/backend/internal/store"
	"speak/backend/internal/topic"
)

type fakeSpeech struct {
	tr       speech.Transcript
	trErr    error
	ttsErr   error
	gotAudio []byte
	gotType  string
	gotText  string
	synths   int
}

func (f *fakeSpeech) Transcribe(_ context.Context, a []byte, ct string) (speech.Transcript, error) {
	f.gotAudio, f.gotType = a, ct
	return f.tr, f.trErr
}

func (f *fakeSpeech) Synthesize(_ context.Context, text string) ([]byte, error) {
	f.gotText = text
	f.synths++
	return []byte("RIFFwav"), f.ttsErr
}

type fakeChat struct {
	reply     string
	err       error
	followUp  string
	followErr error
	followQ   string
	scoreIn   []chat.ScoreAnswer
	scoreErr  error
	history   []chat.Turn
	said      string
}

func (f *fakeChat) Reply(_ context.Context, h []chat.Turn, said string) (string, error) {
	f.history, f.said = h, said
	return f.reply, f.err
}

func (f *fakeChat) FollowUp(_ context.Context, question, answer string) (string, error) {
	f.followQ = question
	return f.followUp, f.followErr
}

func (f *fakeChat) Score(_ context.Context, in []chat.ScoreAnswer) (chat.Assessment, error) {
	f.scoreIn = in
	a := chat.Assessment{FC: chat.Criterion{Band: 6, Reason: "fc"}, LR: chat.Criterion{Band: 6, Reason: "lr"},
		GRA: chat.Criterion{Band: 7, Reason: "gra"}, P: chat.Criterion{Band: 6, Reason: "p"}}
	for range in {
		a.Answers = append(a.Answers, chat.AnswerNote{Notes: "note", Better: "better"})
	}
	return a, f.scoreErr
}

func newDeps() (*fakeSpeech, *fakeChat, http.Handler) {
	s := &fakeSpeech{tr: speech.Transcript{Text: "hello how are you", DurationS: 2}}
	c := &fakeChat{reply: "I am fine, thanks! And you?", followUp: "Why is that?"}
	return s, c, NewRouter(Deps{Speech: s, Chat: c, Topics: testTopics, Log: slog.New(slog.NewTextHandler(io.Discard, nil))})
}

func talkRequest(t *testing.T, audio []byte, ctype, history string) *http.Request {
	return multipartRequest(t, "/api/talk", audio, ctype, map[string]string{"history": history})
}

func multipartRequest(t *testing.T, path string, audio []byte, ctype string, fields map[string]string) *http.Request {
	t.Helper()
	var body bytes.Buffer
	mw := multipart.NewWriter(&body)
	if audio != nil {
		h := textproto.MIMEHeader{}
		h.Set("Content-Disposition", `form-data; name="audio"; filename="a.webm"`)
		h.Set("Content-Type", ctype)
		part, _ := mw.CreatePart(h)
		part.Write(audio)
	}
	for k, v := range fields {
		if v != "" {
			mw.WriteField(k, v)
		}
	}
	mw.Close()
	req := httptest.NewRequest(http.MethodPost, path, &body)
	req.Header.Set("Content-Type", mw.FormDataContentType())
	return req
}

func TestHealth(t *testing.T) {
	_, _, h := newDeps()
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/health", nil))
	if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), `"ok"`) {
		t.Fatalf("got %d %s", rec.Code, rec.Body.String())
	}
}

func TestTalkHappyPath(t *testing.T) {
	s, c, h := newDeps()
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, talkRequest(t, []byte("OPUS"), "audio/webm;codecs=opus", `[{"role":"tutor","text":"Hi!"}]`))
	if rec.Code != http.StatusOK {
		t.Fatalf("status %d: %s", rec.Code, rec.Body.String())
	}
	var resp talkResponse
	if err := json.Unmarshal(rec.Body.Bytes(), &resp); err != nil {
		t.Fatal(err)
	}
	wav, _ := base64.StdEncoding.DecodeString(resp.Audio)
	if resp.Transcript != "hello how are you" || resp.Reply != "I am fine, thanks! And you?" || string(wav) != "RIFFwav" {
		t.Fatalf("resp %+v", resp)
	}
	if string(s.gotAudio) != "OPUS" || s.gotType != "audio/webm" || s.gotText != resp.Reply {
		t.Errorf("speech got audio=%q type=%q text=%q", s.gotAudio, s.gotType, s.gotText)
	}
	if c.said != "hello how are you" || len(c.history) != 1 || c.history[0].Role != "tutor" {
		t.Errorf("chat got said=%q history=%v", c.said, c.history)
	}
	for _, k := range []string{"asr", "chat", "tts"} {
		if _, ok := resp.TimingsMS[k]; !ok {
			t.Errorf("missing timing %s", k)
		}
	}
}

func TestTalkRejections(t *testing.T) {
	big := bytes.Repeat([]byte("x"), MaxUploadBytes+1)
	cases := []struct {
		name   string
		req    func(t *testing.T) *http.Request
		setup  func(*fakeSpeech, *fakeChat)
		status int
	}{
		{"not multipart", func(t *testing.T) *http.Request {
			return httptest.NewRequest(http.MethodPost, "/api/talk", strings.NewReader("x"))
		}, nil, 400},
		{"missing audio", func(t *testing.T) *http.Request { return talkRequest(t, nil, "", `[]`) }, nil, 400},
		{"empty audio", func(t *testing.T) *http.Request { return talkRequest(t, []byte{}, "audio/webm", "") }, nil, 400},
		{"wrong type", func(t *testing.T) *http.Request { return talkRequest(t, []byte("x"), "text/plain", "") }, nil, 415},
		{"too big", func(t *testing.T) *http.Request { return talkRequest(t, big, "audio/webm", "") }, nil, 413},
		{"bad history", func(t *testing.T) *http.Request {
			return talkRequest(t, []byte("x"), "audio/webm", `[{"role":"system","text":"x"}]`)
		}, nil, 400},
		{"too long", func(t *testing.T) *http.Request { return talkRequest(t, []byte("x"), "audio/webm", "") },
			func(s *fakeSpeech, _ *fakeChat) { s.tr.DurationS = 15.5 }, 422},
		{"no speech", func(t *testing.T) *http.Request { return talkRequest(t, []byte("x"), "audio/webm", "") },
			func(s *fakeSpeech, _ *fakeChat) { s.tr.Text = "" }, 422},
		{"asr down", func(t *testing.T) *http.Request { return talkRequest(t, []byte("x"), "audio/webm", "") },
			func(s *fakeSpeech, _ *fakeChat) { s.trErr = errors.New("down") }, 502},
		{"undecodable audio", func(t *testing.T) *http.Request { return talkRequest(t, []byte("x"), "audio/webm", "") },
			func(s *fakeSpeech, _ *fakeChat) { s.trErr = &speech.StatusError{Code: 400} }, 422},
		{"claude fails", func(t *testing.T) *http.Request { return talkRequest(t, []byte("x"), "audio/webm", "") },
			func(_ *fakeSpeech, c *fakeChat) { c.err = errors.New("cli") }, 502},
		{"tts fails", func(t *testing.T) *http.Request { return talkRequest(t, []byte("x"), "audio/webm", "") },
			func(s *fakeSpeech, _ *fakeChat) { s.ttsErr = errors.New("tts") }, 502},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			s, c, h := newDeps()
			if tc.setup != nil {
				tc.setup(s, c)
			}
			rec := httptest.NewRecorder()
			h.ServeHTTP(rec, tc.req(t))
			if rec.Code != tc.status || !strings.Contains(rec.Body.String(), `"error"`) {
				t.Fatalf("got %d %s, want %d", rec.Code, rec.Body.String(), tc.status)
			}
		})
	}
}

var testTopics = []topic.Topic{{ID: "hometown", Title: "Hometown", Questions: []topic.Question{{ID: "q1", Text: "Where is your hometown?"}, {ID: "q2", Text: "Do you like it?"}}}}

func TestTopics(t *testing.T) {
	_, _, h := newDeps()
	get := func(path string) *httptest.ResponseRecorder {
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, path, nil))
		return rec
	}
	rec := get("/api/topics")
	var list []topicSummary
	if err := json.Unmarshal(rec.Body.Bytes(), &list); err != nil || rec.Code != http.StatusOK {
		t.Fatalf("list: %d %s", rec.Code, rec.Body.String())
	}
	if len(list) != 1 || list[0] != (topicSummary{"hometown", "Hometown", 2}) {
		t.Fatalf("list: %+v", list)
	}
	rec = get("/api/topics/hometown")
	var one topic.Topic
	if err := json.Unmarshal(rec.Body.Bytes(), &one); err != nil || rec.Code != http.StatusOK || len(one.Questions) != 2 {
		t.Fatalf("detail: %d %s", rec.Code, rec.Body.String())
	}
	if rec = get("/api/topics/nope"); rec.Code != http.StatusNotFound {
		t.Fatalf("unknown: %d", rec.Code)
	}
}

func TestQuestionAudioCaches(t *testing.T) {
	s := &fakeSpeech{}
	dir := filepath.Join(t.TempDir(), "cache") // not created yet: handler must create it
	h := NewRouter(Deps{Speech: s, Topics: testTopics, CacheDir: dir, Log: slog.New(slog.NewTextHandler(io.Discard, nil))})
	get := func(path string) *httptest.ResponseRecorder {
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, path, nil))
		return rec
	}
	for i := 0; i < 2; i++ {
		rec := get("/api/topics/hometown/questions/q1/audio")
		if rec.Code != http.StatusOK || rec.Header().Get("Content-Type") != "audio/wav" || rec.Body.String() != "RIFFwav" {
			t.Fatalf("call %d: %d %q", i, rec.Code, rec.Body.String())
		}
	}
	if s.synths != 1 || s.gotText != "Where is your hometown?" {
		t.Fatalf("want 1 synth of q1, got %d %q", s.synths, s.gotText)
	}
	for _, p := range []string{"/api/topics/nope/questions/q1/audio", "/api/topics/hometown/questions/q9/audio"} {
		if rec := get(p); rec.Code != http.StatusNotFound {
			t.Fatalf("%s: %d", p, rec.Code)
		}
	}
	s.ttsErr = errors.New("down")
	if rec := get("/api/topics/hometown/questions/q2/audio"); rec.Code != http.StatusBadGateway {
		t.Fatalf("tts error: %d", rec.Code)
	}
	if files, _ := filepath.Glob(filepath.Join(dir, "*")); len(files) != 1 {
		t.Fatalf("want 1 cache file, no temp leftovers: %v", files)
	}
}

func answerRequest(t *testing.T, topicID, qid string, audio []byte) *http.Request {
	return multipartRequest(t, "/api/topics/"+topicID+"/answers", audio, "audio/webm", map[string]string{"qid": qid})
}

func TestAnswerHappyPath(t *testing.T) {
	s, _, h := newDeps()
	s.tr = speech.Transcript{Text: "I come from Yangon", DurationS: 3, Words: []speech.Word{
		{Word: "I", Start: 0.5, End: 0.6, Confidence: 0.9}, {Word: "come", Start: 0.7, End: 0.9, Confidence: 0.9},
		{Word: "from", Start: 1.0, End: 1.2, Confidence: 0.9}, {Word: "Yangon", Start: 2.5, End: 3.0, Confidence: 0.4},
	}}
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, answerRequest(t, "hometown", "q1", []byte("webm")))
	if rec.Code != http.StatusOK {
		t.Fatalf("got %d %s", rec.Code, rec.Body.String())
	}
	var res answerResponse
	if err := json.Unmarshal(rec.Body.Bytes(), &res); err != nil {
		t.Fatal(err)
	}
	if res.QID != "q1" || res.Transcript != "I come from Yangon" || res.Features.Words != 4 ||
		res.Features.LongPauses != 1 || len(res.Features.LowConfidence) != 1 {
		t.Fatalf("got %+v", res)
	}
	if string(s.gotAudio) != "webm" || s.gotType != "audio/webm" {
		t.Fatalf("speech got %q %q", s.gotAudio, s.gotType)
	}
}

func TestAnswerRejections(t *testing.T) {
	cases := []struct {
		name   string
		req    func(t *testing.T) *http.Request
		setup  func(*fakeSpeech)
		status int
	}{
		{"unknown topic", func(t *testing.T) *http.Request { return answerRequest(t, "nope", "q1", []byte("x")) }, nil, 404},
		{"unknown question", func(t *testing.T) *http.Request { return answerRequest(t, "hometown", "q9", []byte("x")) }, nil, 404},
		{"missing qid", func(t *testing.T) *http.Request { return answerRequest(t, "hometown", "", []byte("x")) }, nil, 404},
		{"missing audio", func(t *testing.T) *http.Request { return answerRequest(t, "hometown", "q1", nil) }, nil, 400},
		{"too big", func(t *testing.T) *http.Request {
			return answerRequest(t, "hometown", "q1", bytes.Repeat([]byte("x"), MaxUploadBytes+1))
		}, nil, 413},
		{"wrong type", func(t *testing.T) *http.Request {
			return multipartRequest(t, "/api/topics/hometown/answers", []byte("x"), "text/plain", map[string]string{"qid": "q1"})
		}, nil, 415},
		{"too long", func(t *testing.T) *http.Request { return answerRequest(t, "hometown", "q1", []byte("x")) },
			func(s *fakeSpeech) { s.tr.DurationS = 42.5 }, 422},
		{"no speech", func(t *testing.T) *http.Request { return answerRequest(t, "hometown", "q1", []byte("x")) },
			func(s *fakeSpeech) { s.tr.Text = "" }, 422},
		{"undecodable", func(t *testing.T) *http.Request { return answerRequest(t, "hometown", "q1", []byte("x")) },
			func(s *fakeSpeech) { s.trErr = &speech.StatusError{Code: 400} }, 422},
		{"asr down", func(t *testing.T) *http.Request { return answerRequest(t, "hometown", "q1", []byte("x")) },
			func(s *fakeSpeech) { s.trErr = errors.New("down") }, 502},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			s, _, h := newDeps()
			if tc.setup != nil {
				tc.setup(s)
			}
			rec := httptest.NewRecorder()
			h.ServeHTTP(rec, tc.req(t))
			if rec.Code != tc.status || !strings.Contains(rec.Body.String(), `"error"`) {
				t.Fatalf("got %d %s, want %d", rec.Code, rec.Body.String(), tc.status)
			}
		})
	}
}

func TestAnswerAllowsFortySeconds(t *testing.T) {
	s, _, h := newDeps()
	s.tr.DurationS = 40
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, answerRequest(t, "hometown", "q1", []byte("x")))
	if rec.Code != http.StatusOK {
		t.Fatalf("got %d %s", rec.Code, rec.Body.String())
	}
}

func TestAnswerFollowUp(t *testing.T) {
	long := speech.Transcript{Text: "long", DurationS: 10}
	for i := 0; i < 16; i++ {
		long.Words = append(long.Words, speech.Word{Word: "w", Start: float64(i) * 0.5, End: float64(i)*0.5 + 0.4, Confidence: 0.9})
	}
	cases := []struct {
		name     string
		tr       *speech.Transcript
		isFollow string
		setup    func(*fakeSpeech, *fakeChat)
		want     bool
	}{
		{"short answer gets follow-up", nil, "", nil, true},
		{"long answer does not", &long, "", nil, false},
		{"answer to a follow-up does not", nil, "1", nil, false},
		{"chat failure: answer still ok", nil, "", func(_ *fakeSpeech, c *fakeChat) { c.followErr = errors.New("cli") }, false},
		{"tts failure: answer still ok", nil, "", func(s *fakeSpeech, _ *fakeChat) { s.ttsErr = errors.New("tts") }, false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			s, c, h := newDeps()
			if tc.tr != nil {
				s.tr = *tc.tr
			}
			if tc.setup != nil {
				tc.setup(s, c)
			}
			req := multipartRequest(t, "/api/topics/hometown/answers", []byte("x"), "audio/webm", map[string]string{"qid": "q2", "followUp": tc.isFollow})
			rec := httptest.NewRecorder()
			h.ServeHTTP(rec, req)
			if rec.Code != http.StatusOK {
				t.Fatalf("got %d %s", rec.Code, rec.Body.String())
			}
			var res answerResponse
			_ = json.Unmarshal(rec.Body.Bytes(), &res)
			if got := res.FollowUp != nil; got != tc.want {
				t.Fatalf("followUp present=%v, want %v: %s", got, tc.want, rec.Body.String())
			}
			if tc.want && (res.FollowUp.Text != "Why is that?" || c.followQ != "Do you like it?" || res.FollowUp.Audio == "") {
				t.Fatalf("followUp %+v asked about %q", res.FollowUp, c.followQ)
			}
		})
	}
}

func scoreRequestBody(answers string) *http.Request {
	return httptest.NewRequest(http.MethodPost, "/api/topics/hometown/score", strings.NewReader(`{"answers":`+answers+`}`))
}

func TestScoreHappyPath(t *testing.T) {
	_, c, h := newDeps()
	body := `[{"qid":"q1","transcript":"I am from Yangon","features":{"words":4,"wpm":90,"meanConfidence":0.9,"lowConfidence":["Yangon"]}},
		{"qid":"q1","isFollowUp":true,"question":"Why do you like it?","transcript":"Because the food is great"}]`
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, scoreRequestBody(body))
	if rec.Code != http.StatusOK {
		t.Fatalf("got %d %s", rec.Code, rec.Body.String())
	}
	var rep Report
	if err := json.Unmarshal(rec.Body.Bytes(), &rep); err != nil {
		t.Fatal(err)
	}
	if rep.Overall != 6.5 || len(rep.Criteria) != 4 || rep.Criteria[2].Key != "gra" || rep.Criteria[2].Band != 7 {
		t.Fatalf("bands: %+v", rep)
	}
	if len(rep.Answers) != 2 || rep.Answers[0].Question != "Where is your hometown?" || rep.Answers[1].Question != "Why do you like it?" ||
		rep.Answers[1].Better != "better" || rep.Disclaimer == "" || rep.TopicTitle != "Hometown" {
		t.Fatalf("answers: %+v", rep)
	}
	// Main question text comes from the topic file; measures reach the scorer.
	if c.scoreIn[0].Question != "Where is your hometown?" || !strings.Contains(c.scoreIn[0].Measures, "words=4") ||
		!strings.Contains(c.scoreIn[0].Measures, `"Yangon"`) {
		t.Fatalf("scorer input: %+v", c.scoreIn)
	}
}

func TestScoreRejections(t *testing.T) {
	many := "[" + strings.Repeat(`{"qid":"q1","transcript":"x"},`, maxScoreAnswers) + `{"qid":"q1","transcript":"x"}]`
	cases := map[string]struct {
		req    *http.Request
		status int
	}{
		"unknown topic":     {httptest.NewRequest(http.MethodPost, "/api/topics/nope/score", strings.NewReader(`{"answers":[]}`)), 404},
		"bad json":          {httptest.NewRequest(http.MethodPost, "/api/topics/hometown/score", strings.NewReader(`{`)), 400},
		"no answers":        {scoreRequestBody(`[]`), 400},
		"too many":          {scoreRequestBody(many), 400},
		"unknown question":  {scoreRequestBody(`[{"qid":"q9","transcript":"x"}]`), 400},
		"empty transcript":  {scoreRequestBody(`[{"qid":"q1","transcript":"  "}]`), 400},
		"long transcript":   {scoreRequestBody(`[{"qid":"q1","transcript":"` + strings.Repeat("a", maxAnswerChars+1) + `"}]`), 400},
		"follow-up no text": {scoreRequestBody(`[{"qid":"q1","isFollowUp":true,"transcript":"x"}]`), 400},
		"too big body":      {httptest.NewRequest(http.MethodPost, "/api/topics/hometown/score", strings.NewReader(strings.Repeat(" ", maxScoreBody+1)+"{}")), 400},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			_, _, h := newDeps()
			rec := httptest.NewRecorder()
			h.ServeHTTP(rec, tc.req)
			if rec.Code != tc.status || !strings.Contains(rec.Body.String(), `"error"`) {
				t.Fatalf("got %d %s, want %d", rec.Code, rec.Body.String(), tc.status)
			}
		})
	}
	_, c, h := newDeps()
	c.scoreErr = errors.New("cli")
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, scoreRequestBody(`[{"qid":"q1","transcript":"x"}]`))
	if rec.Code != http.StatusBadGateway {
		t.Fatalf("scorer failure: %d", rec.Code)
	}
}

type failingStore struct{ Store }

func (failingStore) SaveSession(context.Context, string, float64, []byte) (int64, error) {
	return 0, errors.New("disk full")
}

func TestSessionsSavedAndListed(t *testing.T) {
	db, err := store.Open(filepath.Join(t.TempDir(), "speak.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	h := NewRouter(Deps{Speech: &fakeSpeech{}, Chat: &fakeChat{}, Topics: testTopics, Store: db,
		Log: slog.New(slog.NewTextHandler(io.Discard, nil))})
	do := func(req *http.Request) *httptest.ResponseRecorder {
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, req)
		return rec
	}
	if rec := do(httptest.NewRequest(http.MethodGet, "/api/sessions", nil)); rec.Body.String() != "[]\n" {
		t.Fatalf("empty list: %q", rec.Body.String())
	}
	rec := do(scoreRequestBody(`[{"qid":"q1","transcript":"I am from Yangon"}]`))
	var rep Report
	_ = json.Unmarshal(rec.Body.Bytes(), &rep)
	if rec.Code != http.StatusOK || rep.SessionID == 0 {
		t.Fatalf("score: %d %s", rec.Code, rec.Body.String())
	}
	rec = do(httptest.NewRequest(http.MethodGet, "/api/sessions", nil))
	var list []sessionSummary
	_ = json.Unmarshal(rec.Body.Bytes(), &list)
	if len(list) != 1 || list[0].TopicTitle != "Hometown" || list[0].Overall != 6.5 || list[0].ID != rep.SessionID {
		t.Fatalf("list: %s", rec.Body.String())
	}
	rec = do(httptest.NewRequest(http.MethodGet, "/api/sessions/"+strconv.FormatInt(rep.SessionID, 10), nil))
	var saved Report
	_ = json.Unmarshal(rec.Body.Bytes(), &saved)
	if rec.Code != http.StatusOK || saved.Overall != 6.5 || len(saved.Answers) != 1 || saved.Answers[0].Transcript != "I am from Yangon" {
		t.Fatalf("get: %d %s", rec.Code, rec.Body.String())
	}
	for _, p := range []string{"/api/sessions/999", "/api/sessions/abc"} {
		if rec := do(httptest.NewRequest(http.MethodGet, p, nil)); rec.Code != http.StatusNotFound {
			t.Fatalf("%s: %d", p, rec.Code)
		}
	}
}

func TestScoreStillReturnsReportWhenSaveFails(t *testing.T) {
	h := NewRouter(Deps{Speech: &fakeSpeech{}, Chat: &fakeChat{}, Topics: testTopics, Store: failingStore{},
		Log: slog.New(slog.NewTextHandler(io.Discard, nil))})
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, scoreRequestBody(`[{"qid":"q1","transcript":"x"}]`))
	var rep Report
	_ = json.Unmarshal(rec.Body.Bytes(), &rep)
	if rec.Code != http.StatusOK || rep.Overall != 6.5 || rep.SessionID != 0 {
		t.Fatalf("got %d %s", rec.Code, rec.Body.String())
	}
}
