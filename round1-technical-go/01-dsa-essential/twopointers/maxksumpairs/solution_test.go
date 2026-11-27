package maxksumpairs

import "testing"

func TestMaxOperations(t *testing.T) {
	tests := []struct {
		nums []int
		k    int
		want int
	}{
		{[]int{1, 2, 3, 4}, 5, 2},
		{[]int{3, 1, 3, 4, 3}, 6, 1},
	}
	for _, tt := range tests {
		in := append([]int(nil), tt.nums...)
		if got := MaxOperations(in, tt.k); got != tt.want {
			t.Fatalf("MaxOperations(%v, %d) = %d, want %d", tt.nums, tt.k, got, tt.want)
		}
	}
}
