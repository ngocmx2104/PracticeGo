package reorderroutes

import "testing"

func TestMinReorder(t *testing.T) {
	c1 := [][]int{{0, 1}, {1, 3}, {2, 3}, {4, 0}, {4, 5}}
	if got := MinReorder(6, c1); got != 3 {
		t.Fatalf("got %d, want 3", got)
	}
	c2 := [][]int{{1, 0}, {1, 2}, {3, 2}, {3, 4}}
	if got := MinReorder(5, c2); got != 2 {
		t.Fatalf("got %d, want 2", got)
	}
}
