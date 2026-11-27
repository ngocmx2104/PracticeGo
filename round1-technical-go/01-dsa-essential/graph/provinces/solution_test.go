package provinces

import "testing"

func TestFindCircleNum(t *testing.T) {
	if got := FindCircleNum([][]int{{1, 1, 0}, {1, 1, 0}, {0, 0, 1}}); got != 2 {
		t.Fatalf("got %d, want 2", got)
	}
	if got := FindCircleNum([][]int{{1, 0, 0}, {0, 1, 0}, {0, 0, 1}}); got != 3 {
		t.Fatalf("got %d, want 3", got)
	}
}
