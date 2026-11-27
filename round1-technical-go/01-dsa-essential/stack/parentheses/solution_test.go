package parentheses

import "testing"

func TestIsValid(t *testing.T) {
	tests := []struct {
		s    string
		want bool
	}{
		{s: "()", want: true},
		{s: "()[]{}", want: true},
		{s: "(]", want: false},
		{s: "([)]", want: false},
		{s: "{[]}", want: true},
		{s: "", want: true},
		{s: "(", want: false},
		{s: ")", want: false},
		{s: "((", want: false},
		{s: "({[]})", want: true},
	}
	for _, tt := range tests {
		t.Run(tt.s, func(t *testing.T) {
			if got := IsValid(tt.s); got != tt.want {
				t.Fatalf("IsValid(%q) = %v, want %v", tt.s, got, tt.want)
			}
		})
	}
}
