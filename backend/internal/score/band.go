package score

import "math"

// Overall combines the four criterion bands (whole bands 0–9) the IELTS way: take the mean,
// truncate to a quarter, then a .25 rounds up to .5 and a .75 rounds up to the next whole band.
func Overall(fc, lr, gra, p int) float64 {
	quarter := math.Floor(float64(fc+lr+gra+p)) / 4 // sum is an integer, so mean is already a multiple of 0.25
	return math.Ceil(quarter*2) / 2
}

// ValidBand reports whether b is a criterion band the scorer may return.
func ValidBand(b int) bool { return b >= 0 && b <= 9 }
