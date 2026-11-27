package rottingoranges

import "testing"

func TestOrangesRotting(t *testing.T) {
	g1 := [][]int{{2, 1, 1}, {1, 1, 0}, {0, 1, 1}}
	if got := OrangesRotting(g1); got != 4 {
		t.Fatalf("got %d, want 4", got)
	}
	g2 := [][]int{{2, 1, 1}, {0, 1, 1}, {1, 0, 1}}
	if got := OrangesRotting(g2); got != -1 {
		t.Fatalf("got %d, want -1", got)
	}
}
