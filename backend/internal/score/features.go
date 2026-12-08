// Package score computes speaking measures from ASR word timings. Pure: no I/O.
package score

import "math"

// Word is one recognised word with timing (seconds) and ASR confidence (0..1).
type Word struct {
	Text       string
	Start, End float64
	Confidence float64
}

const (
	LongPauseS    = 1.0 // a gap between words longer than this counts as a hesitation
	LowConfidence = 0.5 // words below this were probably unclear
	ShortWords    = 15  // answers under ShortWords words or ShortSpanS seconds get a follow-up
	ShortSpanS    = 6.0
)

// Features are the measurable parts of one answer, given to the band scorer.
type Features struct {
	Words          int      `json:"words"`
	SpanS          float64  `json:"spanS"` // first word start to last word end
	WPM            float64  `json:"wpm"`
	LongPauses     int      `json:"longPauses"`
	MeanPauseS     float64  `json:"meanPauseS"` // mean gap between consecutive words
	MeanConfidence float64  `json:"meanConfidence"`
	LowConfidence  []string `json:"lowConfidence"`
}

func FromWords(words []Word) Features {
	f := Features{Words: len(words), LowConfidence: []string{}}
	if len(words) == 0 {
		return f
	}
	f.SpanS = round2(words[len(words)-1].End - words[0].Start)
	if f.SpanS > 0 {
		f.WPM = round2(float64(len(words)) / f.SpanS * 60)
	}
	var conf, gaps float64
	for i, w := range words {
		conf += w.Confidence
		if w.Confidence < LowConfidence {
			f.LowConfidence = append(f.LowConfidence, w.Text)
		}
		if i > 0 {
			gap := max(0, w.Start-words[i-1].End)
			gaps += gap
			if gap > LongPauseS {
				f.LongPauses++
			}
		}
	}
	f.MeanConfidence = round2(conf / float64(len(words)))
	if len(words) > 1 {
		f.MeanPauseS = round2(gaps / float64(len(words)-1))
	}
	return f
}

// Short reports whether an answer is too brief and deserves one follow-up question.
func (f Features) Short() bool { return f.Words < ShortWords || f.SpanS < ShortSpanS }

func round2(x float64) float64 { return math.Round(x*100) / 100 }
