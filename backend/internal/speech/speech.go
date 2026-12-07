// Package speech is the HTTP client for the speech service (speech/server.py): TTS and ASR.
package speech

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"
)

// Word is one recognised word with timing and model confidence (0..1).
type Word struct {
	Word       string  `json:"word"`
	Start      float64 `json:"start"`
	End        float64 `json:"end"`
	Confidence float64 `json:"confidence"`
}

// Transcript is the raw ASR output.
type Transcript struct {
	Text      string  `json:"text"`
	DurationS float64 `json:"duration_s"`
	Words     []Word  `json:"words"`
}

// StatusError is a non-200 reply from the speech service. Code 400 means the input was bad (e.g. undecodable audio).
type StatusError struct {
	Path string
	Code int
	Body string
}

func (e *StatusError) Error() string {
	return fmt.Sprintf("speech: %s: status %d: %s", e.Path, e.Code, e.Body)
}

type Client struct {
	BaseURL string
	HTTP    *http.Client
}

func New(baseURL string) *Client {
	return &Client{BaseURL: baseURL, HTTP: &http.Client{Timeout: 120 * time.Second}}
}

// Transcribe sends audio as-is. It never sends the expected text (no ASR bias, docs/ARCHITECTURE.md).
func (c *Client) Transcribe(ctx context.Context, audio []byte, contentType string) (Transcript, error) {
	var t Transcript
	body, err := c.post(ctx, "/transcribe", contentType, audio)
	if err != nil {
		return t, err
	}
	if err := json.Unmarshal(body, &t); err != nil {
		return t, fmt.Errorf("speech: bad transcribe response: %w", err)
	}
	return t, nil
}

// Synthesize returns WAV bytes for text.
func (c *Client) Synthesize(ctx context.Context, text string) ([]byte, error) {
	req, _ := json.Marshal(map[string]string{"text": text})
	return c.post(ctx, "/synthesize", "application/json", req)
}

func (c *Client) post(ctx context.Context, path, contentType string, body []byte) ([]byte, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.BaseURL+path, bytes.NewReader(body))
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", contentType)
	resp, err := c.HTTP.Do(req)
	if err != nil {
		return nil, fmt.Errorf("speech: %s: %w", path, err)
	}
	defer resp.Body.Close()
	out, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("speech: %s: read: %w", path, err)
	}
	if resp.StatusCode != http.StatusOK {
		return nil, &StatusError{Path: path, Code: resp.StatusCode, Body: string(bytes.TrimSpace(out))}
	}
	return out, nil
}
