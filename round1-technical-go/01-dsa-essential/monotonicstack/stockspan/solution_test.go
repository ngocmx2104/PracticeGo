package stockspan

import "testing"

func TestStockSpanner(t *testing.T) {
	sp := NewStockSpanner()
	prices := []int{100, 80, 60, 70, 60, 75, 85}
	wants := []int{1, 1, 1, 2, 1, 4, 6}
	for i, p := range prices {
		if got := sp.Next(p); got != wants[i] {
			t.Fatalf("Next(%d) = %d, want %d", p, got, wants[i])
		}
	}
}
