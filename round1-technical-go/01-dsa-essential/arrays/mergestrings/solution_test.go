package mergestrings

import "testing"

func TestMergeAlternately(t *testing.T) {
	tests := []struct {
		w1, w2, want string
	}{
		{"abc", "pqr", "apbqcr"},
		{"ab", "pqrs", "apbqrs"},
		{"abcd", "pq", "apbqcd"},
	}
	for _, tt := range tests {
		if got := MergeAlternately(tt.w1, tt.w2); got != tt.want {
			t.Fatalf("MergeAlternately(%q, %q) = %q, want %q", tt.w1, tt.w2, got, tt.want)
		}
	}
}
