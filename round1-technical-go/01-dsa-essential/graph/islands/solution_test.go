package islands

import "testing"

func grid(rows ...string) [][]byte {
	g := make([][]byte, len(rows))
	for i, r := range rows {
		g[i] = []byte(r)
	}
	return g
}

func TestNumIslands(t *testing.T) {
	tests := []struct {
		name string
		g    [][]byte
		want int
	}{
		{
			name: "one island",
			g: grid(
				"11110",
				"11010",
				"11000",
				"00000",
			),
			want: 1,
		},
		{
			name: "separated",
			g: grid(
				"11000",
				"11000",
				"00100",
				"00011",
			),
			want: 3,
		},
		{name: "empty", g: nil, want: 0},
		{name: "one water", g: grid("0"), want: 0},
		{name: "one land", g: grid("1"), want: 1},
		{name: "diagonal not connected", g: grid("10", "01"), want: 2},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := NumIslands(tt.g); got != tt.want {
				t.Fatalf("NumIslands = %d, want %d", got, tt.want)
			}
		})
	}
}
