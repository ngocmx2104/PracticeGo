package keysandrooms

import "testing"

func TestCanVisitAllRooms(t *testing.T) {
	if !CanVisitAllRooms([][]int{{1}, {2}, {3}, {}}) {
		t.Fatal("expected true")
	}
	if CanVisitAllRooms([][]int{{1, 3}, {3, 0, 1}, {2}, {0}}) {
		t.Fatal("expected false")
	}
}
