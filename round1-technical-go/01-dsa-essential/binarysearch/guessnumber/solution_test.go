package guessnumber

import "testing"

func TestGuessNumber(t *testing.T) {
	pick := 6
	got := GuessNumber(10, func(num int) int {
		if pick < num {
			return -1
		}
		if pick > num {
			return 1
		}
		return 0
	})
	if got != pick {
		t.Fatalf("got %d, want %d", got, pick)
	}
}
