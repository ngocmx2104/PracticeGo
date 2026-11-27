package tribonacci

import "testing"

func TestTribonacci(t *testing.T) {
	if got := Tribonacci(4); got != 4 {
		t.Fatalf("got %d, want 4", got)
	}
	if got := Tribonacci(25); got != 1389537 {
		t.Fatalf("got %d, want 1389537", got)
	}
}
