package reverse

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

func TestReverseList(t *testing.T) {
	tests := []struct {
		name string
		in   []int
		want []int
	}{
		{name: "empty", in: nil, want: nil},
		{name: "one", in: []int{1}, want: []int{1}},
		{name: "three", in: []int{1, 2, 3}, want: []int{3, 2, 1}},
		{name: "two", in: []int{1, 2}, want: []int{2, 1}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := toSlice(ReverseList(fromSlice(tt.in)))
			if !reflect.DeepEqual(got, tt.want) {
				t.Fatalf("ReverseList(%v) = %v, want %v", tt.in, got, tt.want)
			}
		})
	}
}
