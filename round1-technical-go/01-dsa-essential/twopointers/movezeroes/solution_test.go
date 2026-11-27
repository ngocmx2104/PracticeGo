package movezeroes

import (
	"reflect"
	"testing"
)

func TestMoveZeroes(t *testing.T) {
	tests := []struct {
		in, want []int
	}{
		{[]int{0, 1, 0, 3, 12}, []int{1, 3, 12, 0, 0}},
		{[]int{0}, []int{0}},
		{[]int{1, 2, 3}, []int{1, 2, 3}},
	}
	for _, tt := range tests {
		got := append([]int(nil), tt.in...)
		MoveZeroes(got)
		if !reflect.DeepEqual(got, tt.want) {
			t.Fatalf("MoveZeroes(%v) -> %v, want %v", tt.in, got, tt.want)
		}
	}
}
