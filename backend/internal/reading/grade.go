package reading

import (
	"math"
	"strconv"
	"strings"
)

// Mark is one graded question.
type Mark struct {
	N       int          `json:"n"`
	Part    int          `json:"part"` // index into Test.Parts
	Kind    string       `json:"kind"`
	Given   string       `json:"given"`
	Correct bool         `json:"correct"`
	Answer  []string     `json:"answer"` // accepted answers, first = the key's main answer
	Explain *Explanation `json:"explain,omitempty"`
}

type Tally struct {
	Key     string `json:"key"` // part number ("1") or question kind ("tfng")
	Correct int    `json:"correct"`
	Total   int    `json:"total"`
}

type Result struct {
	Score int     `json:"score"`
	Total int     `json:"total"`
	Band  float64 `json:"band"` // approximate: raw score scaled to /40, then the module's table
	Parts []Tally `json:"parts"`
	Kinds []Tally `json:"kinds"`
	Marks []Mark  `json:"marks"`
}

// Grade marks an answer sheet (question number -> what the learner wrote or chose; missing = blank).
func Grade(t Test, given map[int]string) Result {
	var r Result
	kindAt := map[string]int{}
	for pi, p := range t.Parts {
		part := Tally{Key: strconv.Itoa(pi + 1)}
		for _, g := range p.Groups {
			marks := gradeGroup(g, given)
			for i := range marks {
				marks[i].Part = pi
				if e, ok := t.Explain[marks[i].N]; ok {
					marks[i].Explain = &e
				}
				m := marks[i]
				k, ok := kindAt[m.Kind]
				if !ok {
					k = len(r.Kinds)
					kindAt[m.Kind] = k
					r.Kinds = append(r.Kinds, Tally{Key: m.Kind})
				}
				r.Kinds[k].Total++
				part.Total++
				if m.Correct {
					r.Kinds[k].Correct++
					part.Correct++
					r.Score++
				}
			}
			r.Marks = append(r.Marks, marks...)
		}
		r.Parts = append(r.Parts, part)
		r.Total += part.Total
	}
	r.Band = Band(t.Module, r.Score, r.Total)
	return r
}

func gradeGroup(g Group, given map[int]string) []Mark {
	marks := make([]Mark, len(g.Questions))
	if g.Type == "multi" { // any order: each chosen letter that is in the key earns one mark, once
		left := map[string]int{}
		for _, q := range g.Questions {
			left[norm(q.Answer[0])]++
		}
		for i, q := range g.Questions {
			v := norm(given[q.N])
			ok := v != "" && left[v] > 0
			if ok {
				left[v]--
			}
			marks[i] = Mark{N: q.N, Kind: g.Kind, Given: given[q.N], Correct: ok, Answer: q.Answer}
		}
		return marks
	}
	written := g.Type == "gap" && len(g.Options) == 0 || g.Type == "short"
	for i, q := range g.Questions {
		v := given[q.N]
		ok := false
		if strings.TrimSpace(v) != "" && (!written || g.MaxWords == 0 || len(strings.Fields(v)) <= g.MaxWords) {
			for _, a := range q.Answer {
				if written && normWords(v) == normWords(a) || !written && norm(v) == norm(a) {
					ok = true
					break
				}
			}
		}
		marks[i] = Mark{N: q.N, Kind: g.Kind, Given: v, Correct: ok, Answer: q.Answer}
	}
	return marks
}

// Raw score (out of 40) needed for each band, highest first. Commonly published IELTS conversion tables.
var bands = map[string][]struct {
	min  int
	band float64
}{
	"academic": {{39, 9}, {37, 8.5}, {35, 8}, {33, 7.5}, {30, 7}, {27, 6.5}, {23, 6}, {19, 5.5}, {15, 5}, {13, 4.5}, {10, 4}, {8, 3.5}, {6, 3}, {4, 2.5}, {2, 2}, {1, 1}},
	"general":  {{40, 9}, {39, 8.5}, {37, 8}, {36, 7.5}, {34, 7}, {32, 6.5}, {30, 6}, {27, 5.5}, {23, 5}, {19, 4.5}, {15, 4}, {12, 3.5}, {9, 3}, {6, 2.5}, {3, 2}, {1, 1}},
}

// Band converts a raw score to an approximate band. Tests with other than 40 questions are scaled to /40.
func Band(module string, score, total int) float64 {
	if total <= 0 || score <= 0 {
		return 0
	}
	raw := int(math.Round(float64(score) * 40 / float64(total)))
	for _, b := range bands[module] {
		if raw >= b.min {
			return b.band
		}
	}
	return 0
}
