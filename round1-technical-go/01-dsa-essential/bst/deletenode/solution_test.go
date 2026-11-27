package deletenode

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

func inorder(n *TreeNode) []int {
	if n == nil {
		return nil
	}
	out := inorder(n.Left)
	out = append(out, n.Val)
	out = append(out, inorder(n.Right)...)
	return out
}

func TestDeleteNode(t *testing.T) {
	root := buildTree([]any{5, 3, 6, 2, 4, nil, 7})
	got := DeleteNode(root, 3)
	// Duyệt inorder của BST hợp lệ sau khi xóa 3 phải là [2, 4, 5, 6, 7]
	want := []int{2, 4, 5, 6, 7}
	if !reflect.DeepEqual(inorder(got), want) {
		t.Fatalf("inorder after DeleteNode = %v, want %v", inorder(got), want)
	}
}
