package reading

import (
	"fmt"
	"strings"
)

// Context is what a tutor needs to explain one question: the passage with numbered paragraphs,
// the question as the learner saw it, and the accepted answers.
type Context struct {
	Part     int
	Passage  string
	Question string
	Answer   []string
	Kind     string
}

// QuestionContext builds the explanation context for question n. ok=false if there is no such question.
func (t Test) QuestionContext(n int) (Context, bool) {
	for pi, p := range t.Parts {
		for _, g := range p.Groups {
			for _, q := range g.Questions {
				if q.N != n {
					continue
				}
				var b strings.Builder
				fmt.Fprintf(&b, "Title: %s\n", p.Title)
				for i, para := range p.Paragraphs {
					fmt.Fprintf(&b, "[%d] %s%s\n", i, prefix(para.Label), para.Text)
				}
				return Context{Part: pi, Passage: b.String(), Question: describe(g, q), Answer: q.Answer, Kind: g.Kind}, true
			}
		}
	}
	return Context{}, false
}

func prefix(label string) string {
	if label == "" {
		return ""
	}
	return "(" + label + ") "
}

// describe renders question n as the learner saw it, with its blank marked [n] and other blanks [ ].
func describe(g Group, q Question) string {
	var b strings.Builder
	fmt.Fprintf(&b, "Questions %d-%d (%s). %s\n", g.Range[0], g.Range[1], g.Kind, g.Rubric)
	blanks := func(s string) string {
		s = strings.ReplaceAll(s, fmt.Sprintf("{%d}", q.N), fmt.Sprintf("[%d]", q.N))
		for _, x := range g.Questions {
			s = strings.ReplaceAll(s, fmt.Sprintf("{%d}", x.N), "[ ]")
		}
		return s
	}
	if g.Text != "" {
		b.WriteString(blanks(g.Text) + "\n")
	}
	for _, row := range g.Table {
		b.WriteString(blanks(strings.Join(row, " | ")) + "\n")
	}
	if g.Image != "" {
		b.WriteString("(The question labels a diagram from the book; the diagram is not shown here.)\n")
	}
	opts := g.Options
	if g.Type == "mcq" {
		opts = q.Options
	}
	if len(opts) > 0 {
		b.WriteString("Options:\n")
		for _, o := range opts {
			fmt.Fprintf(&b, "  %s %s\n", o.Key, o.Text)
		}
	}
	if q.Text != "" {
		fmt.Fprintf(&b, "Question %d: %s\n", q.N, blanks(q.Text))
	} else {
		fmt.Fprintf(&b, "Question %d is blank [%d].\n", q.N, q.N)
	}
	if g.MaxWords > 0 {
		fmt.Fprintf(&b, "Word limit: %d.\n", g.MaxWords)
	}
	return b.String()
}
