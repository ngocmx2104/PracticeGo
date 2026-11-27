package diffarrays

import (
	"reflect"
	"slices"
	"testing"
)

func TestFindDifference(t *testing.T) {
	got := FindDifference([]int{1, 2, 3}, []int{2, 4, 6})
	if len(got) != 2 {
		t.Fatalf("expected 2 slices, got %v", got)
	}
	slices.Sort(got[0])
	slices.Sort(got[1])
	if !reflect.DeepEqual(got[0], []int{1, 3}) || !reflect.DeepEqual(got[1], []int{4, 6}) {
		t.Fatalf("got %v, want [[1 3] [4 6]]", got)
	}
}
