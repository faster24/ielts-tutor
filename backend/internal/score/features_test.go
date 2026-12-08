package score

import (
	"reflect"
	"testing"
)

func TestFromWords(t *testing.T) {
	words := []Word{
		{"I", 0.5, 0.7, 0.9},
		{"like", 0.8, 1.0, 0.9},
		{"um", 2.5, 2.7, 0.3}, // 1.5 s gap before: long pause; low confidence
		{"football", 2.8, 3.5, 0.8},
	}
	got := FromWords(words)
	want := Features{
		Words: 4, SpanS: 3.0, WPM: 80, LongPauses: 1,
		MeanPauseS:     0.57, // (0.1 + 1.5 + 0.1) / 3
		MeanConfidence: 0.73, LowConfidence: []string{"um"},
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("got %+v\nwant %+v", got, want)
	}
}

func TestFromWordsEdgeCases(t *testing.T) {
	if f := FromWords(nil); f.Words != 0 || f.WPM != 0 || f.LowConfidence == nil {
		t.Fatalf("empty: %+v", f)
	}
	one := FromWords([]Word{{"yes", 1, 1, 1}}) // zero span must not divide by zero
	if one.Words != 1 || one.WPM != 0 || one.MeanPauseS != 0 {
		t.Fatalf("one word: %+v", one)
	}
	overlap := FromWords([]Word{{"a", 0, 1, 1}, {"b", 0.9, 2, 1}}) // overlapping timings: gap clamps to 0
	if overlap.MeanPauseS != 0 {
		t.Fatalf("overlap: %+v", overlap)
	}
}

func TestShort(t *testing.T) {
	cases := []struct {
		f    Features
		want bool
	}{
		{Features{Words: 14, SpanS: 10}, true},
		{Features{Words: 15, SpanS: 5.9}, true},
		{Features{Words: 15, SpanS: 6}, false},
		{Features{Words: 40, SpanS: 20}, false},
	}
	for _, c := range cases {
		if got := c.f.Short(); got != c.want {
			t.Errorf("%+v: got %v", c.f, got)
		}
	}
}
