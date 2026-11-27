package uniquepaths

import "testing"

func TestUniquePaths(t *testing.T) {
	if got := UniquePaths(3, 7); got != 28 {
		t.Fatalf("got %d, want 28", got)
	}
	if got := UniquePaths(3, 2); got != 3 {
		t.Fatalf("got %d, want 3", got)
	}
}
