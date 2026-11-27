package longestsubarrayones

import "testing"

func TestLongestSubarray(t *testing.T) {
	tests := []struct {
		nums []int
		want int
	}{
		{[]int{1, 1, 0, 1}, 3},
		{[]int{0, 1, 1, 1, 0, 1, 1, 0, 1}, 5},
		{[]int{1, 1, 1}, 2},
	}
	for _, tt := range tests {
		if got := LongestSubarray(tt.nums); got != tt.want {
			t.Fatalf("LongestSubarray(%v) = %d, want %d", tt.nums, got, tt.want)
		}
	}
}
