package nearestexit

import "testing"

func TestNearestExit(t *testing.T) {
	m1 := [][]byte{
		{'+', '+', '.', '+'},
		{'.', '.', '.', '+'},
		{'+', '+', '+', '.'},
	}
	if got := NearestExit(m1, []int{1, 2}); got != 1 {
		t.Fatalf("got %d, want 1", got)
	}
	m2 := [][]byte{{'.', '+'}}
	if got := NearestExit(m2, []int{0, 0}); got != -1 {
		t.Fatalf("got %d, want -1", got)
	}
}
