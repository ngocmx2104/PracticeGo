package deletemiddle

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

func TestDeleteMiddle(t *testing.T) {
	tests := []struct {
		in, want []int
	}{
		{[]int{1, 3, 4, 7, 1, 2, 6}, []int{1, 3, 4, 1, 2, 6}},
		{[]int{1, 2, 3, 4}, []int{1, 2, 4}},
		{[]int{2, 1}, []int{2}},
		{[]int{1}, nil},
	}
	for _, tt := range tests {
		if got := toSlice(DeleteMiddle(fromSlice(tt.in))); !reflect.DeepEqual(got, tt.want) {
			t.Fatalf("DeleteMiddle(%v) = %v, want %v", tt.in, got, tt.want)
		}
	}
}
