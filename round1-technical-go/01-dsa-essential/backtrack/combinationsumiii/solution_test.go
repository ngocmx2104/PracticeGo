package combinationsumiii

import (
	"reflect"
	"slices"
	"testing"
)

func TestCombinationSum3(t *testing.T) {
	got := CombinationSum3(3, 7)
	want := [][]int{{1, 2, 4}}
	if len(got) != 1 {
		t.Fatalf("got %v, want %v", got, want)
	}
	slices.Sort(got[0])
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("got %v, want %v", got, want)
	}
	if none := CombinationSum3(4, 1); len(none) != 0 {
		t.Fatalf("expected empty result, got %v", none)
	}
}
