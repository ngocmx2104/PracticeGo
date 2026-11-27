package topk

import (
	"slices"
	"testing"
)

func equalSet(a, b []int) bool {
	if len(a) != len(b) {
		return false
	}
	x, y := append([]int(nil), a...), append([]int(nil), b...)
	slices.Sort(x)
	slices.Sort(y)
	return slices.Equal(x, y)
}

func TestTopKFrequent(t *testing.T) {
	tests := []struct {
		name string
		nums []int
		k    int
		want []int
	}{
		{name: "basic", nums: []int{1, 1, 1, 2, 2, 3}, k: 2, want: []int{1, 2}},
		{name: "single", nums: []int{1}, k: 1, want: []int{1}},
		{name: "all", nums: []int{1, 2, 3}, k: 3, want: []int{1, 2, 3}},
		{name: "tie broken by any", nums: []int{4, 4, 5, 5, 6}, k: 2, want: []int{4, 5}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := TopKFrequent(tt.nums, tt.k)
			if !equalSet(got, tt.want) {
				t.Fatalf("TopKFrequent(%v, %d) = %v, want set %v", tt.nums, tt.k, got, tt.want)
			}
		})
	}
}
