package chat

import (
	"context"
	"strings"
	"testing"
)

func TestParseLocated(t *testing.T) {
	l, err := ParseLocated("Here:\n{\"paragraph\": 2, \"quote\": \" make honey \", \"approach\": \"scan for honey\"}")
	if err != nil || l.Paragraph != 2 || l.Quote != "make honey" || l.Approach != "scan for honey" {
		t.Fatalf("%+v %v", l, err)
	}
	for _, bad := range []string{"no json", `{"paragraph":1}`, `{"paragraph":"x"}`} {
		if _, err := ParseLocated(bad); err == nil {
			t.Errorf("%q: want error", bad)
		}
	}
}

func TestLocateSendsKeyAndNoTools(t *testing.T) {
	var gotArgs []string
	var gotIn string
	c := &Client{Bin: "claude", Model: "haiku", Run: func(_ context.Context, _ string, args []string, stdin string) ([]byte, error) {
		gotArgs, gotIn = args, stdin
		return cliResult(`{"paragraph":0,"quote":"make honey","approach":"scan"}`)(context.Background(), "", nil, "")
	}}
	l, err := c.Locate(context.Background(), ReadingItem{Passage: "[0] Bees make honey.", Question: "Question 1: bees", Answer: []string{"TRUE"}})
	if err != nil || l.Quote != "make honey" {
		t.Fatalf("%+v %v", l, err)
	}
	if !strings.Contains(gotIn, "Correct answer (key): TRUE") || !strings.Contains(strings.Join(gotArgs, " "), `--tools  --setting-sources`) {
		t.Fatalf("args %q stdin %q", gotArgs, gotIn)
	}
}
