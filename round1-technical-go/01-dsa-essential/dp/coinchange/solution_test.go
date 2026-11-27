package coinchange

import "testing"

func TestCoinChange(t *testing.T) {
	tests := []struct {
		name   string
		coins  []int
		amount int
		want   int
	}{
		{name: "basic", coins: []int{1, 2, 5}, amount: 11, want: 3},
		{name: "impossible", coins: []int{2}, amount: 3, want: -1},
		{name: "zero", coins: []int{1}, amount: 0, want: 0},
		{name: "one coin", coins: []int{1}, amount: 2, want: 2},
		{name: "skip large", coins: []int{5, 2, 1}, amount: 6, want: 2},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := CoinChange(tt.coins, tt.amount); got != tt.want {
				t.Fatalf("CoinChange(%v, %d) = %d, want %d", tt.coins, tt.amount, got, tt.want)
			}
		})
	}
}
