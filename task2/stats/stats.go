package stats

import (
	"errors"
	"math"
	"sort"
)

// ErrEmpty is returned when statistics are requested for an empty ratings slice.
var ErrEmpty = errors.New("no ratings")

// Mean computes the arithmetic mean of ratings.
func Mean(xs []float64) (float64, error) {
	if len(xs) == 0 {
		return 0, ErrEmpty
	}

	sum := 0.0
	for _, x := range xs {
		sum += x
	}
	return sum / float64(len(xs)), nil
}

// Median computes the median of ratings without modifying xs.
func Median(xs []float64) (float64, error) {
	if len(xs) == 0 {
		return 0, ErrEmpty
	}

	cp := make([]float64, len(xs))
	copy(cp, xs)
	sort.Float64s(cp)

	mid := len(cp) / 2
	if len(cp)%2 == 1 {
		return cp[mid], nil
	}
	return (cp[mid-1] + cp[mid]) / 2.0, nil
}

// MinMax returns the minimum and maximum ratings in xs.
func MinMax(xs []float64) (lo, hi float64, err error) {
	if len(xs) == 0 {
		return 0, 0, ErrEmpty
	}

	lo, hi = xs[0], xs[0]
	for _, x := range xs[1:] {
		if x < lo {
			lo = x
		}
		if x > hi {
			hi = x
		}
	}
	return lo, hi, nil
}

// Histogram rounds each rating with math.Round, ignores values outside 1..5,
// and returns counts for 1 to 5 stars at indices 0..4.
func Histogram(xs []float64) [5]int {
	var hist [5]int
	for _, x := range xs {
		if x < 1 || x > 5 {
			continue
		}
		rounded := int(math.Round(x))
		if rounded >= 1 && rounded <= 5 {
			hist[rounded-1]++
		}
	}
	return hist
}

// TopN returns at most n largest ratings in descending order without modifying xs.
func TopN(xs []float64, n int) []float64 {
	if n <= 0 || len(xs) == 0 {
		return []float64{}
	}
	if n > len(xs) {
		n = len(xs)
	}

	cp := make([]float64, len(xs))
	copy(cp, xs)
	sort.Slice(cp, func(i, j int) bool {
		return cp[i] > cp[j]
	})

	return cp[:n]
}
