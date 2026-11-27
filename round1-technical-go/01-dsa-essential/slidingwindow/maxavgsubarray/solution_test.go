package maxavgsubarray

import (
	"math"
	"testing"
)

func TestFindMaxAverage(t *testing.T) {
	tests := []struct {
		nums []int
		k    int
		want float64
	}{
		{[]int{1, 12, -5, -6, 50, 3}, 4, 12.75},
		{[]int{5}, 1, 5.0},
	}
	for _, tt := range tests {
		got := FindMaxAverage(tt.nums, tt.k)
		if math.Abs(got-tt.want) > 1e-5 {
			t.Fatalf("FindMaxAverage(%v, %d) = %f, want %f", tt.nums, tt.k, got, tt.want)
		}
	}
}
