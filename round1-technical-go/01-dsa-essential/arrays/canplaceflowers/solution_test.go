package canplaceflowers

import "testing"

func TestCanPlaceFlowers(t *testing.T) {
	tests := []struct {
		bed  []int
		n    int
		want bool
	}{
		{[]int{1, 0, 0, 0, 1}, 1, true},
		{[]int{1, 0, 0, 0, 1}, 2, false},
		{[]int{0, 0, 1, 0, 0}, 2, true},
		{[]int{0}, 1, true},
	}
	for _, tt := range tests {
		in := append([]int(nil), tt.bed...)
		if got := CanPlaceFlowers(in, tt.n); got != tt.want {
			t.Fatalf("CanPlaceFlowers(%v, %d) = %v, want %v", tt.bed, tt.n, got, tt.want)
		}
	}
}
