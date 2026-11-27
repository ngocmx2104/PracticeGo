package lettercombinations

import (
	"reflect"
	"slices"
	"testing"
)

func TestLetterCombinations(t *testing.T) {
	got := LetterCombinations("23")
	slices.Sort(got)
	want := []string{"ad", "ae", "af", "bd", "be", "bf", "cd", "ce", "cf"}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("got %v, want %v", got, want)
	}
	if empty := LetterCombinations(""); len(empty) != 0 {
		t.Fatalf("expected empty slice for empty input, got %v", empty)
	}
}
