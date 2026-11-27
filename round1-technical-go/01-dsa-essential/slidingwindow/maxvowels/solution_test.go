package maxvowels

import "testing"

func TestMaxVowels(t *testing.T) {
	tests := []struct {
		s    string
		k    int
		want int
	}{
		{"abciiidef", 3, 3},
		{"aeiou", 2, 2},
		{"leetcode", 3, 2},
	}
	for _, tt := range tests {
		if got := MaxVowels(tt.s, tt.k); got != tt.want {
			t.Fatalf("MaxVowels(%q, %d) = %d, want %d", tt.s, tt.k, got, tt.want)
		}
	}
}
