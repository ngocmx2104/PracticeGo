package increasingtriplet

import "testing"

func TestIncreasingTriplet(t *testing.T) {
	tests := []struct {
		nums []int
		want bool
	}{
		{[]int{1, 2, 3, 4, 5}, true},
		{[]int{5, 4, 3, 2, 1}, false},
		{[]int{2, 1, 5, 0, 4, 6}, true},
	}
	for _, tt := range tests {
		if got := IncreasingTriplet(tt.nums); got != tt.want {
			t.Fatalf("IncreasingTriplet(%v) = %v, want %v", tt.nums, got, tt.want)
		}
	}
}
