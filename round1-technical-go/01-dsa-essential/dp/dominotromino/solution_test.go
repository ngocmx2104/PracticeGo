package dominotromino

import "testing"

func TestNumTilings(t *testing.T) {
	if got := NumTilings(3); got != 5 {
		t.Fatalf("got %d, want 5", got)
	}
	if got := NumTilings(1); got != 1 {
		t.Fatalf("got %d, want 1", got)
	}
}
