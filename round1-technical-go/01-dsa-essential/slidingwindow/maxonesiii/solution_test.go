package maxonesiii

import "testing"

func TestLongestOnes(t *testing.T) {
	tests := []struct {
		nums []int
		k    int
		want int
	}{
		{[]int{1, 1, 1, 0, 0, 0, 1, 1, 1, 1, 0}, 2, 6},
		{[]int{0, 0, 1, 1, 0, 0, 1, 1, 1, 0, 1, 1, 0, 0, 0, 1, 1, 1, 1}, 3, 10},
	}
	for _, tt := range tests {
		if got := LongestOnes(tt.nums, tt.k); got != tt.want {
			t.Fatalf("LongestOnes(%v, %d) = %d, want %d", tt.nums, tt.k, got, tt.want)
		}
	}
}
