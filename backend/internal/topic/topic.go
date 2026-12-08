// Package topic loads the speaking-test topics we author in resources/topics.
package topic

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

type Question struct {
	ID   string `json:"id"`
	Text string `json:"text"`
}

type Topic struct {
	ID        string     `json:"id"`
	Title     string     `json:"title"`
	Questions []Question `json:"questions"`
}

// Load reads and validates every *.json in dir. Any invalid topic is an error (fail fast at startup).
func Load(dir string) ([]Topic, error) {
	files, err := filepath.Glob(filepath.Join(dir, "*.json"))
	if err != nil {
		return nil, err
	}
	sort.Strings(files)
	seen := map[string]bool{}
	var topics []Topic
	for _, f := range files {
		data, err := os.ReadFile(f)
		if err != nil {
			return nil, err
		}
		var t Topic
		if err := json.Unmarshal(data, &t); err != nil {
			return nil, fmt.Errorf("topic %s: %w", f, err)
		}
		if err := t.validate(); err != nil {
			return nil, fmt.Errorf("topic %s: %w", f, err)
		}
		if seen[t.ID] {
			return nil, fmt.Errorf("topic %s: duplicate id %q", f, t.ID)
		}
		seen[t.ID] = true
		topics = append(topics, t)
	}
	if len(topics) == 0 {
		return nil, fmt.Errorf("no topics in %s", dir)
	}
	return topics, nil
}

func (t Topic) validate() error {
	if strings.TrimSpace(t.ID) == "" || strings.TrimSpace(t.Title) == "" {
		return fmt.Errorf("id and title are required")
	}
	if len(t.Questions) == 0 {
		return fmt.Errorf("no questions")
	}
	seen := map[string]bool{}
	for _, q := range t.Questions {
		if strings.TrimSpace(q.ID) == "" || strings.TrimSpace(q.Text) == "" {
			return fmt.Errorf("question id and text are required")
		}
		if seen[q.ID] {
			return fmt.Errorf("duplicate question id %q", q.ID)
		}
		seen[q.ID] = true
	}
	return nil
}
