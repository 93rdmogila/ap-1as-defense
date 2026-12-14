package main

import (
	"fmt"
	"strings"

	"github.com/93rdmogila/ap-1as-defense/task2/stats"
)

func formatSlice(xs []float64) string {
	parts := make([]string, len(xs))
	for i, x := range xs {
		parts[i] = fmt.Sprintf("%g", x)
	}
	return "[" + strings.Join(parts, " ") + "]"
}

func main() {
	ratings := []float64{4.5, 3, 5, 2.5, 4, 5, 3.5, 1, 4.5}

	fmt.Printf("ratings: %s\n", formatSlice(ratings))

	mean, _ := stats.Mean(ratings)
	median, _ := stats.Median(ratings)
	minVal, maxVal, _ := stats.MinMax(ratings)
	fmt.Printf("mean %.2f, median %.2f, min %g, max %g\n", mean, median, minVal, maxVal)

	hist := stats.Histogram(ratings)
	for stars := 5; stars >= 1; stars-- {
		count := hist[stars-1]
		bars := strings.Repeat("#", count)
		if count > 0 {
			fmt.Printf("%d stars | %-4s %d\n", stars, bars, count)
		} else {
			fmt.Printf("%d stars | %d\n", stars, count)
		}
	}

	fmt.Printf("top 3: %s\n", formatSlice(stats.TopN(ratings, 3)))
	fmt.Printf("top 20: %s\n", formatSlice(stats.TopN(ratings, 20)))
	fmt.Printf("ratings unchanged: %s\n", formatSlice(ratings))

	var empty []float64
	if _, err := stats.Mean(empty); err != nil {
		fmt.Printf("Mean(empty): %v\n", err)
	}
	if _, err := stats.Median(empty); err != nil {
		fmt.Printf("Median(empty): %v\n", err)
	}
	if _, _, err := stats.MinMax(empty); err != nil {
		fmt.Printf("MinMax(empty): %v\n", err)
	}
}
