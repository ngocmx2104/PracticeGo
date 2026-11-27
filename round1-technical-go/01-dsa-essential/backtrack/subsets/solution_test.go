package subsets

import (
	"slices"
	"testing"
)

func normalize(sets [][]int) [][]int {
	out := make([][]int, len(sets))
	for i, s := range sets {
		cp := append([]int(nil), s...)
		slices.Sort(cp)
		out[i] = cp
	}
	slices.SortFunc(out, func(a, b []int) int { return slices.Compare(a, b) })
	return out
}

func TestSubsets(t *testing.T) {
	tests := []struct {
		name string
		nums []int
		want [][]int
	}{
		{
			name: "three",
			nums: []int{1, 2, 3},
			want: [][]int{{}, {1}, {2}, {3}, {1, 2}, {1, 3}, {2, 3}, {1, 2, 3}},
		},
		{name: "empty", nums: nil, want: [][]int{{}}},
		{name: "one", nums: []int{0}, want: [][]int{{}, {0}}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := normalize(Subsets(tt.nums))
			want := normalize(tt.want)
			if len(got) != len(want) {
				t.Fatalf("len %d, want %d\ngot  %v", len(got), len(want), got)
			}
			for i := range want {
				if !slices.Equal(got[i], want[i]) {
					t.Fatalf("got %v, want %v", got, want)
				}
			}
		})
	}
}
