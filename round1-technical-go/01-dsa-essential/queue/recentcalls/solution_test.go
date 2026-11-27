package recentcalls

import "testing"

func TestRecentCounter(t *testing.T) {
	rc := NewRecentCounter()
	inputs := []int{1, 100, 3001, 3002}
	wants := []int{1, 2, 3, 3}
	for i, ts := range inputs {
		if got := rc.Ping(ts); got != wants[i] {
			t.Fatalf("Ping(%d) = %d, want %d", ts, got, wants[i])
		}
	}
}
