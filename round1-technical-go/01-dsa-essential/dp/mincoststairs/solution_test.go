package mincoststairs

import "testing"

func TestMinCostClimbingStairs(t *testing.T) {
	if got := MinCostClimbingStairs([]int{10, 15, 20}); got != 15 {
		t.Fatalf("got %d, want 15", got)
	}
	if got := MinCostClimbingStairs([]int{1, 100, 1, 1, 1, 100, 1, 1, 100, 1}); got != 6 {
		t.Fatalf("got %d, want 6", got)
	}
}
