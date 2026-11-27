package singlenumber

import "testing"

func TestSingleNumber(t *testing.T) {
	if got := SingleNumber([]int{4, 1, 2, 1, 2}); got != 4 {
		t.Fatalf("got %d, want 4", got)
	}
}
