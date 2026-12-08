package score

import "testing"

func TestOverall(t *testing.T) {
	cases := []struct {
		fc, lr, gra, p int
		want           float64
	}{
		{6, 6, 6, 6, 6},
		{6, 6, 6, 7, 6.5}, // 6.25 -> 6.5
		{6, 6, 7, 7, 6.5}, // 6.5 stays
		{6, 7, 7, 7, 7},   // 6.75 -> 7
		{9, 9, 9, 9, 9},
		{0, 0, 0, 1, 0.5},
		{4, 5, 5, 5, 5}, // 4.75 -> 5
	}
	for _, c := range cases {
		if got := Overall(c.fc, c.lr, c.gra, c.p); got != c.want {
			t.Errorf("Overall(%d,%d,%d,%d) = %v, want %v", c.fc, c.lr, c.gra, c.p, got, c.want)
		}
	}
	if ValidBand(-1) || ValidBand(10) || !ValidBand(0) || !ValidBand(9) {
		t.Error("ValidBand bounds")
	}
}
