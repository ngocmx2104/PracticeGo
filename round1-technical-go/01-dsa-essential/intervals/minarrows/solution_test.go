package minarrows

import "testing"

func TestFindMinArrowShots(t *testing.T) {
	if got := FindMinArrowShots([][]int{{10, 16}, {2, 8}, {1, 6}, {7, 12}}); got != 2 {
		t.Fatalf("got %d, want 2", got)
	}
	if got := FindMinArrowShots([][]int{{1, 2}, {3, 4}, {5, 6}, {7, 8}}); got != 4 {
		t.Fatalf("got %d, want 4", got)
	}
}
