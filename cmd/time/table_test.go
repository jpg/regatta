package main

import (
	"math"
	"testing"
)

// The expected values were counted by hand from the possible orders.
func TestMannWhitney(t *testing.T) {
	seq := func(from, n int) (l []float64) {
		for i := range n {
			l = append(l, float64(from+i))
		}
		return l
	}
	for _, c := range []struct {
		a, b []float64
		p    float64
	}{
		{seq(1, 3), seq(4, 3), 0.1},
		{seq(1, 10), seq(11, 10), 2.0 / 184756},
		{seq(11, 10), seq(1, 10), 2.0 / 184756},
		{[]float64{1, 3, 5}, []float64{2, 4, 6}, 0.7},
		{[]float64{1, 2, 4}, []float64{3, 5, 6}, 0.2},
		{seq(1, 5), seq(1, 5), 1},
	} {
		if p := mannWhitney(c.a, c.b); math.Abs(p-c.p) > 1e-9 {
			t.Errorf("mannWhitney(%v, %v) = %v, want %v", c.a, c.b, p, c.p)
		}
	}
}

func TestShows(t *testing.T) {
	steady := []float64{100, 101, 100.5, 101.5, 102, 100.2, 101.1, 100.7, 101.9, 100.1}
	noisy := []float64{100, 130, 105, 140, 110, 100, 125, 150, 101, 118}
	if !shows(steady, 200) || shows(noisy, 200) || shows(steady[:5], 200) {
		t.Error("wrong answer for steady times, noisy times, or too few times")
	}
}
