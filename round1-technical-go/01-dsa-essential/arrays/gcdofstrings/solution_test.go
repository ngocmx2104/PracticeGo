package gcdofstrings

import "testing"

func TestGcdOfStrings(t *testing.T) {
	tests := []struct {
		s1, s2, want string
	}{
		{"ABCABC", "ABC", "ABC"},
		{"ABABAB", "ABAB", "AB"},
		{"LEET", "CODE", ""},
	}
	for _, tt := range tests {
		if got := GcdOfStrings(tt.s1, tt.s2); got != tt.want {
			t.Fatalf("GcdOfStrings(%q, %q) = %q, want %q", tt.s1, tt.s2, got, tt.want)
		}
	}
}
