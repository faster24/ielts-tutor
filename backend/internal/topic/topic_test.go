package topic

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func write(t *testing.T, dir, name, body string) {
	t.Helper()
	if err := os.WriteFile(filepath.Join(dir, name), []byte(body), 0o644); err != nil {
		t.Fatal(err)
	}
}

func TestLoadRealTopics(t *testing.T) {
	topics, err := Load("../../../resources/topics")
	if err != nil {
		t.Fatal(err)
	}
	if len(topics) != 10 {
		t.Fatalf("want 10 topics, got %d", len(topics))
	}
}

func TestLoadRejectsInvalid(t *testing.T) {
	ok := `{"id":"a","title":"A","questions":[{"id":"q1","text":"Hi?"}]}`
	cases := map[string][]string{
		"duplicate id":          {ok, ok},
		"no questions":          {`{"id":"a","title":"A","questions":[]}`},
		"empty text":            {`{"id":"a","title":"A","questions":[{"id":"q1","text":" "}]}`},
		"duplicate question id": {`{"id":"a","title":"A","questions":[{"id":"q1","text":"x"},{"id":"q1","text":"y"}]}`},
		"missing title":         {`{"id":"a","questions":[{"id":"q1","text":"x"}]}`},
		"bad json":              {`{`},
	}
	for name, files := range cases {
		t.Run(name, func(t *testing.T) {
			dir := t.TempDir()
			for i, body := range files {
				write(t, dir, string(rune('a'+i))+".json", body)
			}
			if _, err := Load(dir); err == nil {
				t.Fatal("want error")
			}
		})
	}
	if _, err := Load(t.TempDir()); err == nil || !strings.Contains(err.Error(), "no topics") {
		t.Fatalf("empty dir: got %v", err)
	}
}
