package reversevowels

import "testing"

func TestReverseVowels(t *testing.T) {
	tests := []struct {
		in, want string
	}{
		{"IceCreAm", "AceCreIm"},
		{"leetcode", "leotcede"},
		{"bcdf", "bcdf"},
	}
	for _, tt := range tests {
		if got := ReverseVowels(tt.in); got != tt.want {
			t.Fatalf("ReverseVowels(%q) = %q, want %q", tt.in, got, tt.want)
		}
	}
}
