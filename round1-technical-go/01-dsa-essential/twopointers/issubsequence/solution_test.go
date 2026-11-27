package issubsequence

import "testing"

func TestIsSubsequence(t *testing.T) {
	tests := []struct {
		s, tr string
		want  bool
	}{
		{"abc", "ahbgdc", true},
		{"axc", "ahbgdc", false},
		{"", "ahbgdc", true},
	}
	for _, tt := range tests {
		if got := IsSubsequence(tt.s, tt.tr); got != tt.want {
			t.Fatalf("IsSubsequence(%q, %q) = %v, want %v", tt.s, tt.tr, got, tt.want)
		}
	}
}
