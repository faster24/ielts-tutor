package reading

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func fixture() Test {
	return Test{ID: "t1", Title: "Test 1", Module: "academic", Parts: []Part{{
		Title:      "Bees",
		Paragraphs: []Paragraph{{Label: "A", Text: "Bees make honey in the hive. They are calm at night."}},
		Groups: []Group{
			{Kind: "tfng", Type: "choice", Range: [2]int{1, 2}, Rubric: "r",
				Options:   []Option{{Key: "TRUE"}, {Key: "FALSE"}, {Key: "NOT GIVEN"}},
				Questions: []Question{{N: 1, Text: "Bees make honey.", Answer: []string{"TRUE"}}, {N: 2, Text: "x", Answer: []string{"NOT GIVEN"}}}},
			{Kind: "multi", Type: "multi", Range: [2]int{3, 4}, Rubric: "r", Pick: 2,
				Options:   []Option{{Key: "A"}, {Key: "B"}, {Key: "C"}},
				Questions: []Question{{N: 3, Answer: []string{"A"}}, {N: 4, Answer: []string{"C"}}}},
			{Kind: "summary", Type: "gap", Range: [2]int{5, 6}, Rubric: "r", Text: "{5} and {6}", MaxWords: 2,
				Questions: []Question{{N: 5, Answer: []string{"honey"}}, {N: 6, Answer: []string{"the fabric", "the type of fabric"}}}},
			{Kind: "mcq", Type: "mcq", Range: [2]int{7, 7}, Rubric: "r",
				Questions: []Question{{N: 7, Text: "Why?", Options: []Option{{Key: "A"}, {Key: "B"}}, Answer: []string{"B"}}}},
		},
	}}}
}

func TestValidateRejectsBadTests(t *testing.T) {
	cases := map[string]func(*Test){
		"bad module":          func(x *Test) { x.Module = "ielts" },
		"gap in numbering":    func(x *Test) { x.Parts[0].Groups[1].Range = [2]int{4, 5} },
		"answer not option":   func(x *Test) { x.Parts[0].Groups[0].Questions[0].Answer = []string{"MAYBE"} },
		"no answer":           func(x *Test) { x.Parts[0].Groups[2].Questions[0].Answer = nil },
		"multi pick mismatch": func(x *Test) { x.Parts[0].Groups[1].Pick = 3 },
		"mcq without options": func(x *Test) { x.Parts[0].Groups[3].Questions[0].Options = nil },
		"missing image":       func(x *Test) { x.Parts[0].Groups[2].Image = "nope.png" },
		"unknown type":        func(x *Test) { x.Parts[0].Groups[0].Type = "essay" },
		"quote not in text": func(x *Test) {
			x.Explain = map[int]Explanation{1: {Part: 0, Paragraph: 0, Quote: "wasps", Approach: "scan"}}
		},
	}
	if err := fixture().validate(t.TempDir()); err != nil {
		t.Fatalf("good fixture: %v", err)
	}
	for name, breakIt := range cases {
		x := fixture()
		breakIt(&x)
		if err := x.validate(t.TempDir()); err == nil {
			t.Errorf("%s: want error", name)
		}
	}
	ok := fixture()
	ok.Explain = map[int]Explanation{1: {Part: 0, Paragraph: 0, Quote: "make honey", Approach: "scan"}, 2: {Part: 0, Paragraph: -1, Approach: "silent"}}
	if err := ok.validate(t.TempDir()); err != nil {
		t.Fatalf("valid explanation rejected: %v", err)
	}
}

func TestGrade(t *testing.T) {
	x := fixture()
	x.Explain = map[int]Explanation{1: {Paragraph: 0, Quote: "make honey", Approach: "scan"}}
	r := Grade(x, map[int]string{
		1: "true",      // case-insensitive
		2: "FALSE",     // wrong
		3: "C", 4: "A", // multi: any order
		5: " Honey. ", // spacing and trailing punctuation
		6: "fabric",   // leading article optional ("the fabric")
		7: "",         // blank
	})
	want := map[int]bool{1: true, 2: false, 3: true, 4: true, 5: true, 6: true, 7: false}
	for _, m := range r.Marks {
		if m.Correct != want[m.N] {
			t.Errorf("q%d given %q: correct=%v, want %v", m.N, m.Given, m.Correct, want[m.N])
		}
	}
	if r.Score != 5 || r.Total != 7 || len(r.Parts) != 1 || r.Parts[0].Correct != 5 {
		t.Fatalf("score %d/%d parts %+v", r.Score, r.Total, r.Parts)
	}
	if r.Marks[0].Explain == nil || r.Marks[1].Explain != nil {
		t.Fatal("explanations not attached to marks")
	}
	kinds := map[string]Tally{}
	for _, k := range r.Kinds {
		kinds[k.Key] = k
	}
	if kinds["tfng"] != (Tally{"tfng", 1, 2}) || kinds["multi"] != (Tally{"multi", 2, 2}) {
		t.Fatalf("kinds %+v", r.Kinds)
	}
	// multi: the same right letter twice earns one mark; too many words fails a gap
	r = Grade(x, map[int]string{3: "A", 4: "A", 5: "lots of honey"})
	if r.Marks[2].Correct == r.Marks[3].Correct || r.Marks[4].Correct {
		t.Fatalf("duplicate multi / word limit: %+v", r.Marks[2:5])
	}
}

func TestBand(t *testing.T) {
	cases := []struct {
		module       string
		score, total int
		want         float64
	}{
		{"academic", 40, 40, 9}, {"academic", 30, 40, 7}, {"academic", 23, 40, 6}, {"academic", 22, 40, 5.5},
		{"general", 30, 40, 6}, {"general", 40, 40, 9}, {"general", 0, 40, 0},
		{"academic", 41, 41, 9}, {"academic", 31, 41, 7}, // 31/41 -> 30/40
	}
	for _, c := range cases {
		if got := Band(c.module, c.score, c.total); got != c.want {
			t.Errorf("Band(%s, %d/%d) = %v, want %v", c.module, c.score, c.total, got, c.want)
		}
	}
}

func TestPublicHidesAnswers(t *testing.T) {
	x := fixture()
	x.Explain = map[int]Explanation{1: {Approach: "scan"}}
	b, _ := json.Marshal(x.Public())
	if strings.Contains(string(b), `"answer"`) || strings.Contains(string(b), "scan") {
		t.Fatalf("public test leaks answers: %s", b)
	}
	if x.Parts[0].Groups[0].Questions[0].Answer == nil {
		t.Fatal("Public modified the original test")
	}
}

func TestLoadDir(t *testing.T) {
	dir := t.TempDir()
	b, _ := json.Marshal(book{Book: "B", Tests: []Test{fixture()}})
	os.WriteFile(filepath.Join(dir, "b.json"), b, 0o644)
	os.WriteFile(filepath.Join(dir, "b.overrides.json"), []byte(`not read`), 0o644)
	os.WriteFile(filepath.Join(dir, "b.explain.json"), []byte(`{"t1":{"1":{"part":0,"paragraph":0,"quote":"calm at night","approach":"a"}}}`), 0o644)
	tests, err := Load(dir)
	if err != nil || len(tests) != 1 || tests[0].Book != "B" || tests[0].Explain[1].Quote != "calm at night" {
		t.Fatalf("load: %+v %v", tests, err)
	}
	os.WriteFile(filepath.Join(dir, "c.json"), b, 0o644) // same test id again
	if _, err := Load(dir); err == nil {
		t.Fatal("duplicate id: want error")
	}
}

// The real book data (if present on this machine) must always load.
func TestRealData(t *testing.T) {
	dir := filepath.Join("..", "..", "..", "resources", "reading")
	if _, err := os.Stat(filepath.Join(dir, "cambridge-1.json")); err != nil {
		t.Skip("no reading data")
	}
	tests, err := Load(dir)
	if err != nil {
		t.Fatal(err)
	}
	academic, general := 0, 0
	for _, x := range tests {
		if x.Module == "academic" {
			academic++
		} else {
			general++
		}
	}
	if academic != 4 || general != 1 {
		t.Fatalf("want 4 academic + 1 general, got %d + %d", academic, general)
	}
}

func TestQuestionContext(t *testing.T) {
	tests, err := Load("../../../resources/reading")
	if err != nil {
		t.Skip("no real data:", err)
	}
	tt, _ := Find(tests, "cam1-ac-1")
	c, ok := tt.QuestionContext(2)
	if !ok || c.Part != 0 || !strings.Contains(c.Question, "[2]") || strings.Contains(c.Question, "{") || !strings.Contains(c.Passage, "[0] ") || len(c.Answer) == 0 {
		t.Fatalf("%+v", c)
	}
	if _, ok := tt.QuestionContext(99); ok {
		t.Fatal("q99 should not exist")
	}
}
