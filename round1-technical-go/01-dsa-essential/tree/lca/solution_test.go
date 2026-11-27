package lca

import "testing"

func TestLowestCommonAncestor(t *testing.T) {
	n7 := &TreeNode{Val: 7}
	n4 := &TreeNode{Val: 4}
	n5 := &TreeNode{Val: 5, Left: &TreeNode{Val: 6}, Right: &TreeNode{Val: 2, Left: n7, Right: n4}}
	n1 := &TreeNode{Val: 1, Left: &TreeNode{Val: 0}, Right: &TreeNode{Val: 8}}
	root := &TreeNode{Val: 3, Left: n5, Right: n1}

	if got := LowestCommonAncestor(root, n5, n1); got != root {
		t.Fatalf("expected root(3), got %v", got)
	}
	if got := LowestCommonAncestor(root, n5, n4); got != n5 {
		t.Fatalf("expected node(5), got %v", got)
	}
}
