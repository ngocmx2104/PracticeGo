package smallestinfset

import "testing"

func TestSmallestInfiniteSet(t *testing.T) {
	s := NewSmallestInfiniteSet()
	s.AddBack(2)
	if got := s.PopSmallest(); got != 1 {
		t.Fatalf("got %d, want 1", got)
	}
	if got := s.PopSmallest(); got != 2 {
		t.Fatalf("got %d, want 2", got)
	}
	if got := s.PopSmallest(); got != 3 {
		t.Fatalf("got %d, want 3", got)
	}
	s.AddBack(1)
	if got := s.PopSmallest(); got != 1 {
		t.Fatalf("got %d, want 1", got)
	}
}
