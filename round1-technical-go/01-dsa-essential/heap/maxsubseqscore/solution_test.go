package maxsubseqscore

import "testing"

func TestMaxScore(t *testing.T) {
	if got := MaxScore([]int{1, 3, 3, 2}, []int{2, 1, 3, 4}, 3); got != 12 {
		t.Fatalf("got %d, want 12", got)
	}
	if got := MaxScore([]int{4, 2, 3, 1, 1}, []int{7, 5, 10, 9, 6}, 1); got != 30 {
		t.Fatalf("got %d, want 30", got)
	}
}
