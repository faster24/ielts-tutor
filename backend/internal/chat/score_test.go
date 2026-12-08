package chat

import (
	"context"
	"errors"
	"slices"
	"strings"
	"testing"
)

const goodScore = `{"fc":{"band":6,"reason":"ok"},"lr":{"band":5,"reason":"ok"},"gra":{"band":6,"reason":"ok"},"p":{"band":6,"reason":"ok"},
"answers":[{"notes":"n1","better":"b1"},{"notes":"n2","better":"b2"}]}`

func TestParseAssessment(t *testing.T) {
	a, err := ParseAssessment("Here you go:\n```json\n"+goodScore+"\n```", 2)
	if err != nil || a.LR.Band != 5 || a.Answers[1].Better != "b2" {
		t.Fatalf("got %+v %v", a, err)
	}
	bad := map[string]string{
		"no json":       "sorry",
		"band too high": strings.Replace(goodScore, `"band":5`, `"band":10`, 1),
		"negative":      strings.Replace(goodScore, `"band":5`, `"band":-1`, 1),
		"half band":     strings.Replace(goodScore, `"band":5`, `"band":5.5`, 1),
		"empty reason":  strings.Replace(goodScore, `"band":5,"reason":"ok"`, `"band":5,"reason":" "`, 1),
		"missing p":     strings.Replace(goodScore, `"p":{"band":6,"reason":"ok"},`, ``, 1),
	}
	for name, reply := range bad {
		if _, err := ParseAssessment(reply, 2); err == nil {
			t.Errorf("%s: want error", name)
		}
	}
	if _, err := ParseAssessment(goodScore, 3); err == nil {
		t.Error("answer count mismatch: want error")
	}
}

func TestScoreRetriesOnceAndUsesScoreModel(t *testing.T) {
	calls := 0
	var gotArgs []string
	var gotStdin string
	replies := []string{"not json", goodScore}
	c := &Client{Model: "haiku", ScoreModel: "sonnet", Run: func(ctx context.Context, bin string, args []string, stdin string) ([]byte, error) {
		gotArgs, gotStdin = args, stdin
		calls++
		return cliResult(replies[calls-1])(ctx, bin, args, stdin)
	}}
	in := []ScoreAnswer{{"Where is your hometown?", "Yangon", "words=1"}, {"Why?", "It is nice", "words=3"}}
	a, err := c.Score(context.Background(), in)
	if err != nil || calls != 2 || a.FC.Band != 6 {
		t.Fatalf("got %+v %v after %d calls", a, err, calls)
	}
	if !slices.Contains(gotArgs, "sonnet") || !slices.Contains(gotArgs, "--strict-mcp-config") {
		t.Errorf("args %v", gotArgs)
	}
	if !strings.Contains(gotStdin, "<answer>It is nice</answer>") || !strings.Contains(gotStdin, "Measures: words=3") {
		t.Errorf("stdin %q", gotStdin)
	}
	calls, replies = 0, []string{"bad", "still bad"}
	if _, err := c.Score(context.Background(), in); err == nil || calls != 2 {
		t.Fatalf("want error after 2 calls, got %v after %d", err, calls)
	}

	// A failed CLI call is retried once too.
	calls = 0
	flaky := &Client{ScoreModel: "sonnet", Run: func(ctx context.Context, bin string, args []string, stdin string) ([]byte, error) {
		calls++
		if calls == 1 {
			return nil, errors.New("overloaded")
		}
		return cliResult(goodScore)(ctx, bin, args, stdin)
	}}
	if _, err := flaky.Score(context.Background(), in); err != nil || calls != 2 {
		t.Fatalf("flaky cli: %v after %d calls", err, calls)
	}
}
