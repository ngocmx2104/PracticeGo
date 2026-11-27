package maxarea

import "testing"

func TestMaxArea(t *testing.T) {
	tests := []struct {
		h    []int
		want int
	}{
		{[]int{1, 8, 6, 2, 5, 4, 8, 3, 7}, 49},
		{[]int{1, 1}, 1},
	}
	for _, tt := range tests {
		if got := MaxArea(tt.h); got != tt.want {
			t.Fatalf("MaxArea(%v) = %d, want %d", tt.h, got, tt.want)
		}
	}
}
