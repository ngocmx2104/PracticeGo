package highestaltitude

import "testing"

func TestLargestAltitude(t *testing.T) {
	tests := []struct {
		gain []int
		want int
	}{
		{[]int{-5, 1, 5, 0, -7}, 1},
		{[]int{-4, -3, -2, -1, 4, 3, 2}, 0},
	}
	for _, tt := range tests {
		if got := LargestAltitude(tt.gain); got != tt.want {
			t.Fatalf("LargestAltitude(%v) = %d, want %d", tt.gain, got, tt.want)
		}
	}
}
