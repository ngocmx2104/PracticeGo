package houserobber

import "testing"

func TestRob(t *testing.T) {
	if got := Rob([]int{1, 2, 3, 1}); got != 4 {
		t.Fatalf("got %d, want 4", got)
	}
	if got := Rob([]int{2, 7, 9, 3, 1}); got != 12 {
		t.Fatalf("got %d, want 12", got)
	}
}
