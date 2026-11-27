package removestars

import "testing"

func TestRemoveStars(t *testing.T) {
	tests := []struct {
		in, want string
	}{
		{"leet**cod*e", "lecoe"},
		{"erase*****", ""},
	}
	for _, tt := range tests {
		if got := RemoveStars(tt.in); got != tt.want {
			t.Fatalf("RemoveStars(%q) = %q, want %q", tt.in, got, tt.want)
		}
	}
}
