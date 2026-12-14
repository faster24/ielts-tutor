// Command reading-explain writes <book>.explain.json: for every reading question, the passage words that
// justify the key and how to find them. Run once per book (resumable: questions already done are skipped).
//
//	cd backend && go run ./cmd/reading-explain -book ../resources/reading/cambridge-1.json
package main

import (
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"log/slog"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"time"

	"speak/backend/internal/chat"
	"speak/backend/internal/config"
	"speak/backend/internal/logging"
	"speak/backend/internal/reading"
)

type explainFile = map[string]map[int]reading.Explanation

func main() {
	cfg := config.Load()
	bookPath := flag.String("book", "../resources/reading/cambridge-1.json", "converted book JSON")
	only := flag.String("test", "", "only this test id")
	parallel := flag.Int("parallel", 4, "concurrent Claude calls")
	flag.Parse()
	log := logging.New(os.Stderr, "info")

	var ids struct {
		Tests []struct {
			ID string `json:"id"`
		} `json:"tests"`
	}
	if err := readJSON(*bookPath, &ids); err != nil {
		fail(log, err)
	}
	outPath := strings.TrimSuffix(*bookPath, ".json") + ".explain.json"
	out := explainFile{}
	if _, err := os.Stat(outPath); err == nil {
		if err := readJSON(outPath, &out); err != nil {
			fail(log, err)
		}
	}
	// Load validates the existing explanations too, so a hand-edited file with a bad quote fails here.
	tests, err := reading.Load(filepath.Dir(*bookPath))
	if err != nil {
		fail(log, err)
	}
	inBook := map[string]bool{}
	for _, t := range ids.Tests {
		inBook[t.ID] = true
	}

	claude := chat.New(cfg.ClaudeBin, cfg.ClaudeModel, cfg.ScoreModel)
	var mu sync.Mutex
	var wg sync.WaitGroup
	sem := make(chan struct{}, *parallel)
	var flagged []string
	for _, t := range tests {
		if !inBook[t.ID] || (*only != "" && t.ID != *only) {
			continue
		}
		for _, n := range numbers(t) {
			if _, done := out[t.ID][n]; done {
				continue
			}
			wg.Add(1)
			go func() {
				defer wg.Done()
				sem <- struct{}{}
				defer func() { <-sem }()
				e, ok, err := explain(claude, t, n)
				mu.Lock()
				defer mu.Unlock()
				if err != nil {
					log.Error("explain failed", "test", t.ID, "n", n, "err", err)
					return
				}
				if !ok {
					flagged = append(flagged, fmt.Sprintf("%s q%d", t.ID, n))
				}
				if out[t.ID] == nil {
					out[t.ID] = map[int]reading.Explanation{}
				}
				out[t.ID][n] = e
				if err := writeJSON(outPath, out); err != nil { // after every answer: a crash loses nothing
					fail(log, err)
				}
				log.Info("explained", "test", t.ID, "n", n, "quote_found", ok)
			}()
		}
	}
	wg.Wait()
	sort.Strings(flagged)
	log.Info("done", "out", outPath, "flagged_no_quote", flagged)
}

// explain asks Claude, retrying once if the quote is not verbatim. ok=false: kept the approach, dropped the quote.
func explain(c *chat.Client, t reading.Test, n int) (reading.Explanation, bool, error) {
	qc, _ := t.QuestionContext(n)
	it := chat.ReadingItem{Passage: qc.Passage, Question: qc.Question, Answer: qc.Answer}
	var last chat.Located
	for try := 0; try < 2; try++ {
		ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
		l, err := c.Locate(ctx, it)
		cancel()
		if err != nil {
			if try == 1 {
				return reading.Explanation{}, false, err
			}
			continue
		}
		last = l
		if q, ok := verbatim(t.Parts[qc.Part], l); ok {
			return reading.Explanation{Part: qc.Part, Paragraph: l.Paragraph, Quote: q, Approach: l.Approach}, true, nil
		}
		if l.Paragraph < 0 {
			return reading.Explanation{Part: qc.Part, Paragraph: -1, Approach: l.Approach}, true, nil
		}
	}
	return reading.Explanation{Part: qc.Part, Paragraph: -1, Approach: last.Approach}, false, nil
}

// verbatim returns the quote as it appears in the paragraph, forgiving only curly vs straight quotes and a trailing full stop.
func verbatim(p reading.Part, l chat.Located) (string, bool) {
	if l.Paragraph < 0 || l.Paragraph >= len(p.Paragraphs) || l.Quote == "" {
		return "", false
	}
	text := p.Paragraphs[l.Paragraph].Text
	for _, q := range []string{l.Quote, strings.TrimSuffix(l.Quote, "."), strings.NewReplacer("'", "’", `"`, "“").Replace(l.Quote)} {
		if q != "" && strings.Contains(text, q) {
			return q, true
		}
	}
	return "", false
}

func numbers(t reading.Test) []int {
	var ns []int
	for _, p := range t.Parts {
		for _, g := range p.Groups {
			for _, q := range g.Questions {
				ns = append(ns, q.N)
			}
		}
	}
	return ns
}

func readJSON(path string, v any) error {
	b, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	return json.Unmarshal(b, v)
}

func writeJSON(path string, v any) error {
	b, err := json.MarshalIndent(v, "", "  ")
	if err != nil {
		return err
	}
	tmp := path + ".tmp"
	if err := os.WriteFile(tmp, append(b, '\n'), 0o644); err != nil {
		return err
	}
	return os.Rename(tmp, path)
}

func fail(log *slog.Logger, err error) {
	log.Error("reading-explain failed", "err", err)
	os.Exit(1)
}
