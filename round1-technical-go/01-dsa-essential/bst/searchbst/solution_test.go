package searchbst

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

func TestSearchBST(t *testing.T) {
	root := buildTree([]any{4, 2, 7, 1, 3})
	got := SearchBST(root, 2)
	if got == nil || got.Val != 2 {
		t.Fatalf("got %v, want node with Val=2", got)
	}
	if SearchBST(root, 5) != nil {
		t.Fatal("expected nil for missing key")
	}
}
