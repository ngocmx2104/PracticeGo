package goodnodes

import "testing"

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

func TestGoodNodes(t *testing.T) {
	if got := GoodNodes(buildTree([]any{3, 1, 4, 3, nil, 1, 5})); got != 4 {
		t.Fatalf("got %d, want 4", got)
	}
	if got := GoodNodes(buildTree([]any{3, 3, nil, 4, 2})); got != 3 {
		t.Fatalf("got %d, want 3", got)
	}
}
