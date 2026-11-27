package minflips

import "testing"

func TestMinFlips(t *testing.T) {
	if got := MinFlips(2, 6, 5); got != 3 {
		t.Fatalf("got %d, want 3", got)
	}
	if got := MinFlips(4, 2, 7); got != 1 {
		t.Fatalf("got %d, want 1", got)
	}
}
