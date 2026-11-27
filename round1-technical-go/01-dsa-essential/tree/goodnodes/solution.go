package goodnodes

type TreeNode struct {
	Val   int
	Left  *TreeNode
	Right *TreeNode
}

// LC 1448: Count Good Nodes in Binary Tree.
// Node X là "tốt" nếu trên đường từ root tới X không có node nào có giá trị lớn hơn X.Val.
func GoodNodes(root *TreeNode) int {
	panic("implement me")
}
