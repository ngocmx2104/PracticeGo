package closestr

import "testing"

func TestCloseStrings(t *testing.T) {
	tests := []struct {
		w1, w2 string
		want   bool
	}{
		{"abc", "bca", true},
		{"a", "aa", false},
		{"cabbba", "abbccc", true},
		{"uau", "ssx", false},
	}
	for _, tt := range tests {
		if got := CloseStrings(tt.w1, tt.w2); got != tt.want {
			t.Fatalf("CloseStrings(%q, %q) = %v, want %v", tt.w1, tt.w2, got, tt.want)
		}
	}
}
