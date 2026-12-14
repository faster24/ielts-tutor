// Package reading loads IELTS reading tests built by scripts/convert-reading.py, hides their answers
// from the browser and grades submitted answer sheets. Pure apart from Load (no HTTP, no exec).
package reading

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
)

// TimeLimitSec is the IELTS reading time: 60 minutes for three passages.
const TimeLimitSec = 3600

type Option struct {
	Key  string `json:"key"`
	Text string `json:"text,omitempty"`
}

type Question struct {
	N       int      `json:"n"`
	Text    string   `json:"text,omitempty"`
	Options []Option `json:"options,omitempty"` // mcq only
	Answer  []string `json:"answer,omitempty"`  // accepted answers; stripped by Public
}

// Group is one "Questions x-y" block. Type says how it is answered:
// choice (one option per question), mcq (own options per question), multi (pick N options, any order),
// gap (blanks {n} inside Text or Table, or labels on Image), short (free text per question).
type Group struct {
	Kind      string     `json:"kind"` // tfng, ynng, headings, matching, summary, ... (for per-type stats)
	Type      string     `json:"type"`
	Range     [2]int     `json:"range"`
	Title     string     `json:"title,omitempty"`
	Rubric    string     `json:"rubric"`
	Text      string     `json:"text,omitempty"`
	Table     [][]string `json:"table,omitempty"`
	Options   []Option   `json:"options,omitempty"`
	Pick      int        `json:"pick,omitempty"`
	MaxWords  int        `json:"maxWords,omitempty"`
	Image     string     `json:"image,omitempty"`
	Questions []Question `json:"questions"`
}

type Paragraph struct {
	Label   string `json:"label,omitempty"`
	Text    string `json:"text"`
	Heading bool   `json:"heading,omitempty"`
}

type Part struct {
	Title      string      `json:"title"`
	Paragraphs []Paragraph `json:"paragraphs"`
	Groups     []Group     `json:"groups"`
}

type Test struct {
	ID     string `json:"id"`
	Title  string `json:"title"`
	Module string `json:"module"` // academic | general
	Book   string `json:"book,omitempty"`
	Parts  []Part `json:"parts"`
	// Explain holds evidence and approach per question number; never sent before submit.
	Explain map[int]Explanation `json:"-"`
}

// Explanation says where the answer is and how to find it. Written once by cmd/reading-explain.
type Explanation struct {
	Part      int    `json:"part"`      // index into Parts
	Paragraph int    `json:"paragraph"` // index into Part.Paragraphs; -1 = no quote (e.g. NOT GIVEN)
	Quote     string `json:"quote,omitempty"`
	Approach  string `json:"approach"`
}

type book struct {
	Book  string `json:"book"`
	Tests []Test `json:"tests"`
}

// Load reads every book file in dir (not *.overrides.json / *.explain.json) plus its <name>.explain.json
// if present, and validates all of it. Any problem is an error (fail fast at startup).
func Load(dir string) ([]Test, error) {
	files, err := filepath.Glob(filepath.Join(dir, "*.json"))
	if err != nil {
		return nil, err
	}
	sort.Strings(files)
	seen := map[string]bool{}
	var tests []Test
	for _, f := range files {
		if strings.HasSuffix(f, ".overrides.json") || strings.HasSuffix(f, ".explain.json") {
			continue
		}
		var b book
		if err := readJSON(f, &b); err != nil {
			return nil, err
		}
		explain := map[string]map[int]Explanation{}
		if ef := strings.TrimSuffix(f, ".json") + ".explain.json"; fileExists(ef) {
			if err := readJSON(ef, &explain); err != nil {
				return nil, err
			}
		}
		for _, t := range b.Tests {
			t.Book = b.Book
			t.Explain = explain[t.ID]
			if err := t.validate(dir); err != nil {
				return nil, fmt.Errorf("reading %s: test %s: %w", f, t.ID, err)
			}
			if seen[t.ID] {
				return nil, fmt.Errorf("reading %s: duplicate test id %q", f, t.ID)
			}
			seen[t.ID] = true
			tests = append(tests, t)
		}
	}
	return tests, nil
}

func readJSON(path string, v any) error {
	data, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	if err := json.Unmarshal(data, v); err != nil {
		return fmt.Errorf("reading %s: %w", path, err)
	}
	return nil
}

func fileExists(p string) bool { _, err := os.Stat(p); return err == nil }

var imageName = regexp.MustCompile(`^[a-z0-9-]+\.png$`)

func (t Test) validate(dir string) error {
	if t.ID == "" || t.Title == "" {
		return fmt.Errorf("id and title are required")
	}
	if t.Module != "academic" && t.Module != "general" {
		return fmt.Errorf("module must be academic or general, got %q", t.Module)
	}
	if len(t.Parts) == 0 {
		return fmt.Errorf("no parts")
	}
	next := 1
	for pi, p := range t.Parts {
		if len(p.Paragraphs) == 0 || len(p.Groups) == 0 {
			return fmt.Errorf("part %d: needs paragraphs and groups", pi+1)
		}
		for _, g := range p.Groups {
			if err := g.validate(next, dir); err != nil {
				return fmt.Errorf("questions %d-%d: %w", g.Range[0], g.Range[1], err)
			}
			next = g.Range[1] + 1
		}
	}
	for n, e := range t.Explain {
		if n < 1 || n >= next {
			return fmt.Errorf("explanation for unknown question %d", n)
		}
		if e.Approach == "" || e.Part < 0 || e.Part >= len(t.Parts) {
			return fmt.Errorf("explanation %d: needs approach and a valid part", n)
		}
		if e.Paragraph < 0 {
			continue
		}
		paras := t.Parts[e.Part].Paragraphs
		if e.Paragraph >= len(paras) || e.Quote == "" || !strings.Contains(paras[e.Paragraph].Text, e.Quote) {
			return fmt.Errorf("explanation %d: quote not found in part %d paragraph %d", n, e.Part+1, e.Paragraph+1)
		}
	}
	return nil
}

func (g Group) validate(first int, dir string) error {
	if g.Range[0] != first || g.Range[1] < g.Range[0] || len(g.Questions) != g.Range[1]-g.Range[0]+1 {
		return fmt.Errorf("range must start at %d and match its questions", first)
	}
	if g.Rubric == "" {
		return fmt.Errorf("rubric is required")
	}
	keys := map[string]bool{}
	for _, o := range g.Options {
		keys[norm(o.Key)] = true
	}
	switch g.Type {
	case "choice", "multi":
		if len(keys) < 2 {
			return fmt.Errorf("%s needs options", g.Type)
		}
		if g.Type == "multi" && g.Pick != len(g.Questions) {
			return fmt.Errorf("multi: pick must equal question count")
		}
	case "mcq", "short":
	case "gap":
		if g.Text == "" && g.Table == nil && g.Image == "" {
			return fmt.Errorf("gap needs text, table or image")
		}
	default:
		return fmt.Errorf("unknown type %q", g.Type)
	}
	if g.Image != "" && (!imageName.MatchString(g.Image) || !fileExists(filepath.Join(dir, "img", g.Image))) {
		return fmt.Errorf("image %q missing", g.Image)
	}
	for i, q := range g.Questions {
		if q.N != first+i {
			return fmt.Errorf("question numbers must run in order")
		}
		if len(q.Answer) == 0 {
			return fmt.Errorf("question %d has no answer", q.N)
		}
		opts := keys
		if g.Type == "mcq" {
			opts = map[string]bool{}
			for _, o := range q.Options {
				opts[norm(o.Key)] = true
			}
			if len(opts) < 2 || q.Text == "" {
				return fmt.Errorf("mcq %d needs text and options", q.N)
			}
		}
		if g.Type == "choice" || g.Type == "mcq" || g.Type == "multi" || (g.Type == "gap" && len(keys) > 0) {
			for _, a := range q.Answer {
				if !opts[norm(a)] {
					return fmt.Errorf("question %d: answer %q is not an option", q.N, a)
				}
			}
		}
	}
	return nil
}

// Find returns the test with this id.
func Find(tests []Test, id string) (Test, bool) {
	for _, t := range tests {
		if t.ID == id {
			return t, true
		}
	}
	return Test{}, false
}

// Count is the number of questions in the test.
func (t Test) Count() int {
	n := 0
	for _, p := range t.Parts {
		for _, g := range p.Groups {
			n += len(g.Questions)
		}
	}
	return n
}

// Public is the test as the learner sees it before submitting: no answers, no explanations.
func (t Test) Public() Test {
	out := t
	out.Explain = nil
	out.Parts = make([]Part, len(t.Parts))
	for pi, p := range t.Parts {
		p.Groups = append([]Group(nil), p.Groups...)
		for gi, g := range p.Groups {
			qs := make([]Question, len(g.Questions))
			for qi, q := range g.Questions {
				q.Answer = nil
				qs[qi] = q
			}
			p.Groups[gi].Questions = qs
		}
		out.Parts[pi] = p
	}
	return out
}

var (
	space    = regexp.MustCompile(`\s+`)
	article  = regexp.MustCompile(`^(the|a|an) `)
	trailing = regexp.MustCompile(`[.,;:!?]+$`)
)

// norm makes answers comparable: case, spacing, curly quotes, trailing punctuation.
func norm(s string) string {
	s = strings.NewReplacer("’", "'", "‘", "'", "–", "-", "—", "-").Replace(strings.ToLower(s))
	s = space.ReplaceAllString(strings.TrimSpace(s), " ")
	s = strings.ReplaceAll(s, " - ", "-")
	return trailing.ReplaceAllString(s, "")
}

// normWords is norm for written answers: a leading article never decides a mark ("the fabric" = "fabric").
func normWords(s string) string { return article.ReplaceAllString(norm(s), "") }
