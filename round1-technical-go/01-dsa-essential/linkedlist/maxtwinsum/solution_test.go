package maxtwinsum

import "testing"

func fromSlice(vals []int) *ListNode {
	var head, tail *ListNode
	for _, v := range vals {
		n := &ListNode{Val: v}
		if head == nil {
			head, tail = n, n
			continue
		}
		tail.Next = n
		tail = n
	}
	return head
}

func toSlice(head *ListNode) []int {
	var out []int
	for n := head; n != nil; n = n.Next {
		out = append(out, n.Val)
	}
	return out
}

func TestPairSum(t *testing.T) {
	tests := []struct {
		in   []int
		want int
	}{
		{[]int{5, 4, 2, 1}, 6},
		{[]int{4, 2, 2, 3}, 7},
		{[]int{1, 100000}, 100001},
	}
	for _, tt := range tests {
		if got := PairSum(fromSlice(tt.in)); got != tt.want {
			t.Fatalf("PairSum(%v) = %d, want %d", tt.in, got, tt.want)
		}
	}
}
