package decodestring

import "testing"

func TestDecodeString(t *testing.T) {
	tests := []struct {
		in, want string
	}{
		{"3[a]2[bc]", "aaabcbc"},
		{"3[a2[c]]", "accaccacc"},
		{"2[abc]3[cd]ef", "abcabccdcdcdef"},
	}
	for _, tt := range tests {
		if got := DecodeString(tt.in); got != tt.want {
			t.Fatalf("DecodeString(%q) = %q, want %q", tt.in, got, tt.want)
		}
	}
}
