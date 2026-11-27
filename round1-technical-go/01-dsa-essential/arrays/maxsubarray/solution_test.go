package maxsubarray

import "testing"

func TestMaxSubArray(t *testing.T) {
	tests := []struct {
		name string
		nums []int
		want int
	}{
		{name: "mixed", nums: []int{-2, 1, -3, 4, -1, 2, 1, -5, 4}, want: 6},
		{name: "single", nums: []int{-1}, want: -1},
		{name: "all negative", nums: []int{-3, -2, -5}, want: -2},
		{name: "all positive", nums: []int{1, 2, 3}, want: 6},
		{name: "starts negative", nums: []int{-2, 1}, want: 1},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := MaxSubArray(tt.nums); got != tt.want {
				t.Fatalf("MaxSubArray(%v) = %d, want %d", tt.nums, got, tt.want)
			}
		})
	}
}
