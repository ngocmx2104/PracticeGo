package eraseoverlap

import "testing"

func TestEraseOverlapIntervals(t *testing.T) {
	if got := EraseOverlapIntervals([][]int{{1, 2}, {2, 3}, {3, 4}, {1, 3}}); got != 1 {
		t.Fatalf("got %d, want 1", got)
	}
	if got := EraseOverlapIntervals([][]int{{1, 2}, {1, 2}, {1, 2}}); got != 2 {
		t.Fatalf("got %d, want 2", got)
	}
}
