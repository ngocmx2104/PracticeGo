package rightsideview

import (
	"reflect"
	"testing"
)

func buildTree(vals []any) *TreeNode {
	if len(vals) == 0 || vals[0] == nil {
		return nil
	}
	root := &TreeNode{Val: vals[0].(int)}
	queue := []*TreeNode{root}
	i := 1
	for len(queue) > 0 && i < len(vals) {
		curr := queue[0]
		queue = queue[1:]
		if i < len(vals) && vals[i] != nil {
			curr.Left = &TreeNode{Val: vals[i].(int)}
			queue = append(queue, curr.Left)
		}
		i++
		if i < len(vals) && vals[i] != nil {
			curr.Right = &TreeNode{Val: vals[i].(int)}
			queue = append(queue, curr.Right)
		}
		i++
	}
	return root
}

func TestRightSideView(t *testing.T) {
	root := buildTree([]any{1, 2, 3, nil, 5, nil, 4})
	want := []int{1, 3, 4}
	if got := RightSideView(root); !reflect.DeepEqual(got, want) {
		t.Fatalf("got %v, want %v", got, want)
	}
}
