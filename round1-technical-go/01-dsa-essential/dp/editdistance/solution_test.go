package editdistance

import "testing"

func TestMinDistance(t *testing.T) {
	if got := MinDistance("horse", "ros"); got != 3 {
		t.Fatalf("got %d, want 3", got)
	}
	if got := MinDistance("intention", "execution"); got != 5 {
		t.Fatalf("got %d, want 5", got)
	}
}
