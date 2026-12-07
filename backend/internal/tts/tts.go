// Package tts is the client for the Kokoro TTS service (tts/server.py).
// Feature not built yet: see feature-lists.json "tts-synthesize".
package tts

type Client struct {
	BaseURL string
}

func New(baseURL string) *Client { return &Client{BaseURL: baseURL} }
