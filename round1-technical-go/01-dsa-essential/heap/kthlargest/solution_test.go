package kthlargest

import "testing"

func TestFindKthLargest(t *testing.T) {
	if got := FindKthLargest([]int{3, 2, 1, 5, 6, 4}, 2); got != 5 {
		t.Fatalf("got %d, want 5", got)
	}
	if got := FindKthLargest([]int{3, 2, 3, 1, 2, 4, 5, 5, 6}, 4); got != 4 {
		t.Fatalf("got %d, want 4", got)
	}
}
