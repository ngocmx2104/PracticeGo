package equalrowcol

import "testing"

func TestEqualPairs(t *testing.T) {
	g1 := [][]int{{3, 2, 1}, {1, 7, 6}, {2, 7, 7}}
	if got := EqualPairs(g1); got != 1 {
		t.Fatalf("got %d, want 1", got)
	}
	g2 := [][]int{{3, 1, 2, 2}, {1, 4, 4, 5}, {2, 4, 2, 2}, {2, 4, 2, 2}}
	if got := EqualPairs(g2); got != 3 {
		t.Fatalf("got %d, want 3", got)
	}
}
