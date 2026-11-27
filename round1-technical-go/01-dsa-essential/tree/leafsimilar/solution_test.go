package leafsimilar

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

func TestLeafSimilar(t *testing.T) {
	r1 := buildTree([]any{3, 5, 1, 6, 2, 9, 8, nil, nil, 7, 4})
	r2 := buildTree([]any{3, 5, 1, 6, 7, 4, 2, nil, nil, nil, nil, nil, nil, 9, 8})
	if !LeafSimilar(r1, r2) {
		t.Fatal("expected true")
	}
	if LeafSimilar(buildTree([]any{1, 2, 3}), buildTree([]any{1, 3, 2})) {
		t.Fatal("expected false")
	}
}
