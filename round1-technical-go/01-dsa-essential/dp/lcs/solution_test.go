package lcs

import "testing"

func TestLongestCommonSubsequence(t *testing.T) {
	if got := LongestCommonSubsequence("abcde", "ace"); got != 3 {
		t.Fatalf("got %d, want 3", got)
	}
	if got := LongestCommonSubsequence("abc", "def"); got != 0 {
		t.Fatalf("got %d, want 0", got)
	}
}
