package rotated

import "testing"

func TestSearch(t *testing.T) {
	tests := []struct {
		name   string
		nums   []int
		target int
		want   int
	}{
		{name: "mid right", nums: []int{4, 5, 6, 7, 0, 1, 2}, target: 0, want: 4},
		{name: "left half", nums: []int{4, 5, 6, 7, 0, 1, 2}, target: 5, want: 1},
		{name: "missing", nums: []int{4, 5, 6, 7, 0, 1, 2}, target: 3, want: -1},
		{name: "single hit", nums: []int{1}, target: 1, want: 0},
		{name: "single miss", nums: []int{1}, target: 0, want: -1},
		{name: "no rotation", nums: []int{1, 2, 3, 4}, target: 3, want: 2},
		{name: "pivot at one", nums: []int{3, 1}, target: 1, want: 1},
		{name: "last", nums: []int{5, 1, 3}, target: 3, want: 2},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := Search(tt.nums, tt.target); got != tt.want {
				t.Fatalf("Search(%v, %d) = %d, want %d", tt.nums, tt.target, got, tt.want)
			}
		})
	}
}
