package countingbits

import (
	"reflect"
	"testing"
)

func TestCountBits(t *testing.T) {
	if got := CountBits(5); !reflect.DeepEqual(got, []int{0, 1, 1, 2, 1, 2}) {
		t.Fatalf("got %v, want [0 1 1 2 1 2]", got)
	}
}
