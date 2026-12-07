package speech

import (
	"context"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestTranscribeSendsAudioOnly(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, _ := io.ReadAll(r.Body)
		if r.URL.Path != "/transcribe" || r.Header.Get("Content-Type") != "audio/webm" || string(body) != "AUDIO" {
			t.Errorf("unexpected request %s %s %q", r.URL.Path, r.Header.Get("Content-Type"), body)
		}
		if r.URL.RawQuery != "" {
			t.Errorf("no query params expected (no ASR bias), got %q", r.URL.RawQuery)
		}
		w.Write([]byte(`{"text":"hi there","duration_s":1.5,"words":[{"word":"hi","start":0,"end":0.4,"confidence":0.9}]}`))
	}))
	defer srv.Close()

	got, err := New(srv.URL).Transcribe(context.Background(), []byte("AUDIO"), "audio/webm")
	if err != nil {
		t.Fatal(err)
	}
	if got.Text != "hi there" || got.DurationS != 1.5 || len(got.Words) != 1 || got.Words[0].Confidence != 0.9 {
		t.Fatalf("got %+v", got)
	}
}

func TestSynthesize(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, _ := io.ReadAll(r.Body)
		if r.URL.Path != "/synthesize" || string(body) != `{"text":"Hello"}` {
			t.Errorf("unexpected %s %s", r.URL.Path, body)
		}
		w.Write([]byte("RIFF"))
	}))
	defer srv.Close()

	got, err := New(srv.URL).Synthesize(context.Background(), "Hello")
	if err != nil || string(got) != "RIFF" {
		t.Fatalf("got %q, %v", got, err)
	}
}

func TestNon200IsError(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Error(w, `{"error":"boom"}`, http.StatusInternalServerError)
	}))
	defer srv.Close()

	_, err := New(srv.URL).Synthesize(context.Background(), "x")
	var se *StatusError
	if !errors.As(err, &se) || se.Code != 500 || !strings.Contains(err.Error(), "500") {
		t.Fatalf("want 500 StatusError, got %v", err)
	}
}
