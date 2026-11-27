package findpeak

import "testing"

func TestFindPeakElement(t *testing.T) {
	if got := FindPeakElement([]int{1, 2, 3, 1}); got != 2 {
		t.Fatalf("got %d, want 2", got)
	}
	got2 := FindPeakElement([]int{1, 2, 1, 3, 5, 6, 4})
	if got2 != 1 && got2 != 5 {
		t.Fatalf("got %d, want index 1 or 5", got2)
	}
}
