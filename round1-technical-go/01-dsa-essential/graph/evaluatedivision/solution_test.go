package evaluatedivision

import (
	"math"
	"testing"
)

func TestCalcEquation(t *testing.T) {
	eq := [][]string{{"a", "b"}, {"b", "c"}}
	vals := []float64{2.0, 3.0}
	qs := [][]string{{"a", "c"}, {"b", "a"}, {"a", "e"}, {"a", "a"}, {"x", "x"}}
	want := []float64{6.0, 0.5, -1.0, 1.0, -1.0}
	got := CalcEquation(eq, vals, qs)
	if len(got) != len(want) {
		t.Fatalf("got %v, want %v", got, want)
	}
	for i := range want {
		if math.Abs(got[i]-want[i]) > 1e-5 {
			t.Fatalf("idx %d: got %f, want %f", i, got[i], want[i])
		}
	}
}
