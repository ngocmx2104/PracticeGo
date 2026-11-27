package longestzigzag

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

func TestLongestZigZag(t *testing.T) {
	r1 := buildTree([]any{1, nil, 1, 1, 1, nil, nil, 1, 1, nil, 1, nil, nil, nil, 1})
	if got := LongestZigZag(r1); got != 3 {
		t.Fatalf("got %d, want 3", got)
	}
}
