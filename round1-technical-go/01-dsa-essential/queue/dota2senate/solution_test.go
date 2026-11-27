package dota2senate

import "testing"

func TestPredictPartyVictory(t *testing.T) {
	tests := []struct {
		in, want string
	}{
		{"RD", "Radiant"},
		{"RDD", "Dire"},
	}
	for _, tt := range tests {
		if got := PredictPartyVictory(tt.in); got != tt.want {
			t.Fatalf("PredictPartyVictory(%q) = %q, want %q", tt.in, got, tt.want)
		}
	}
}
