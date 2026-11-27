package maxdepth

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

func TestMaxDepth(t *testing.T) {
	if got := MaxDepth(buildTree([]any{3, 9, 20, nil, nil, 15, 7})); got != 3 {
		t.Fatalf("got %d, want 3", got)
	}
	if got := MaxDepth(buildTree([]any{1, nil, 2})); got != 2 {
		t.Fatalf("got %d, want 2", got)
	}
}
