# Hint 2 — LC 236 — Lowest Common Ancestor of a Binary Tree

Base case: `if root == nil || root == p || root == q { return root }`. Gọi `left := LowestCommonAncestor(root.Left, p, q)` và `right := LowestCommonAncestor(root.Right, p, q)`. Nếu cả `left != nil && right != nil` thì `root` chính là LCA; ngược lại trả về nhánh khác `nil`.
