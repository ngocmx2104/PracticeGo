package reversewords

import "testing"

func TestReverseWords(t *testing.T) {
	tests := []struct {
		in, want string
	}{
		{"the sky is blue", "blue is sky the"},
		{"  hello world  ", "world hello"},
		{"a good   example", "example good a"},
	}
	for _, tt := range tests {
		if got := ReverseWords(tt.in); got != tt.want {
			t.Fatalf("ReverseWords(%q) = %q, want %q", tt.in, got, tt.want)
		}
	}
}
