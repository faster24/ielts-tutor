package chat

import (
	"context"
	"encoding/json"
	"errors"
	"slices"
	"strings"
	"testing"
)

func TestReplyParsesCLIOutput(t *testing.T) {
	var gotArgs []string
	var gotStdin string
	c := &Client{Bin: "claude", Model: "haiku", Run: func(_ context.Context, bin string, args []string, stdin string) ([]byte, error) {
		gotArgs, gotStdin = args, stdin
		return []byte(`{"type":"result","is_error":false,"result":"  Nice to meet you! Where are you from?  "}`), nil
	}}
	reply, err := c.Reply(context.Background(), nil, "hello I am Ana")
	if err != nil {
		t.Fatal(err)
	}
	if reply != "Nice to meet you! Where are you from?" {
		t.Fatalf("reply %q", reply)
	}
	// No tools, no project settings, haiku model.
	for _, want := range []string{"-p", "--tools", "--setting-sources", "--strict-mcp-config", "haiku"} {
		if !slices.Contains(gotArgs, want) {
			t.Errorf("args missing %q: %v", want, gotArgs)
		}
	}
	if !strings.Contains(gotStdin, "<learner>hello I am Ana</learner>") {
		t.Errorf("stdin %q", gotStdin)
	}
}

func TestReplyErrors(t *testing.T) {
	cases := map[string]Runner{
		"run fails": func(context.Context, string, []string, string) ([]byte, error) { return nil, errors.New("x") },
		"bad json":  func(context.Context, string, []string, string) ([]byte, error) { return []byte("nope"), nil },
		"is_error": func(context.Context, string, []string, string) ([]byte, error) {
			return []byte(`{"is_error":true,"result":"x"}`), nil
		},
		"empty": func(context.Context, string, []string, string) ([]byte, error) { return []byte(`{"result":"  "}`), nil },
	}
	for name, run := range cases {
		if _, err := (&Client{Run: run}).Reply(context.Background(), nil, "hi"); err == nil {
			t.Errorf("%s: want error", name)
		}
	}
}

func TestPromptKeepsLastTurns(t *testing.T) {
	var h []Turn
	for i := 0; i < MaxHistory+5; i++ {
		h = append(h, Turn{Role: "learner", Text: strings.Repeat("a", i+1)})
	}
	h = append(h, Turn{Role: "tutor", Text: "last tutor line"})
	p := Prompt(h, "now")
	if strings.Contains(p, "<learner>a</learner>") {
		t.Error("oldest turn should be dropped")
	}
	if !strings.Contains(p, "You: last tutor line") || !strings.HasSuffix(p, "<learner>now</learner>\n\nYour reply:") {
		t.Errorf("prompt:\n%s", p)
	}
	if got := strings.Count(p, "\n<learner>") + strings.Count(p, "You:"); got > MaxHistory+1 {
		t.Errorf("too many turns: %d", got)
	}
}

func cliResult(text string) Runner {
	return func(context.Context, string, []string, string) ([]byte, error) {
		b, _ := json.Marshal(map[string]any{"is_error": false, "result": text})
		return b, nil
	}
}

func TestFollowUp(t *testing.T) {
	var gotArgs []string
	var gotStdin string
	c := &Client{Bin: "claude", Model: "haiku", Run: func(ctx context.Context, bin string, args []string, stdin string) ([]byte, error) {
		gotArgs, gotStdin = args, stdin
		return cliResult("  \"Why do you like it there?\"\nExtra line  ")(ctx, bin, args, stdin)
	}}
	q, err := c.FollowUp(context.Background(), "Where is your hometown?", "Yangon")
	if err != nil || q != "Why do you like it there?" {
		t.Fatalf("got %q %v", q, err)
	}
	for _, want := range []string{"--tools", "--setting-sources", "--strict-mcp-config", "haiku"} {
		if !slices.Contains(gotArgs, want) {
			t.Errorf("args missing %q", want)
		}
	}
	if !strings.Contains(gotStdin, "<candidate>Yangon</candidate>") || !strings.Contains(gotStdin, "Where is your hometown?") {
		t.Errorf("stdin %q", gotStdin)
	}
	if _, err := (&Client{Run: cliResult(strings.Repeat("a", MaxFollowUpChars+1))}).FollowUp(context.Background(), "q", "a"); err == nil {
		t.Error("too long: want error")
	}
	if _, err := (&Client{Run: cliResult(`""`)}).FollowUp(context.Background(), "q", "a"); err == nil {
		t.Error("empty after trim: want error")
	}
}
