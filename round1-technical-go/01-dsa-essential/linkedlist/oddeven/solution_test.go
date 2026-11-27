package oddeven

import (
	"reflect"
	"testing"
)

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

func TestOddEvenList(t *testing.T) {
	tests := []struct {
		in, want []int
	}{
		{[]int{1, 2, 3, 4, 5}, []int{1, 3, 5, 2, 4}},
		{[]int{2, 1, 3, 5, 6, 4, 7}, []int{2, 3, 6, 7, 1, 5, 4}},
	}
	for _, tt := range tests {
		if got := toSlice(OddEvenList(fromSlice(tt.in))); !reflect.DeepEqual(got, tt.want) {
			t.Fatalf("OddEvenList(%v) = %v, want %v", tt.in, got, tt.want)
		}
	}
}
