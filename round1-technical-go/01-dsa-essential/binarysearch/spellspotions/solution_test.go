package spellspotions

import (
	"reflect"
	"testing"
)

func TestSuccessfulPairs(t *testing.T) {
	got := SuccessfulPairs([]int{5, 1, 3}, []int{1, 2, 3, 4, 5}, 7)
	want := []int{4, 0, 3}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("got %v, want %v", got, want)
	}
}
