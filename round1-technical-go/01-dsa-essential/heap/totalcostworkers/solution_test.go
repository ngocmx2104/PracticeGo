package totalcostworkers

import "testing"

func TestTotalCost(t *testing.T) {
	if got := TotalCost([]int{17, 12, 10, 2, 7, 2, 11, 20, 8}, 3, 4); got != 11 {
		t.Fatalf("got %d, want 11", got)
	}
	if got := TotalCost([]int{1, 2, 4, 1}, 3, 3); got != 4 {
		t.Fatalf("got %d, want 4", got)
	}
}
