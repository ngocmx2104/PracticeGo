# Hint 2 — LC 104 — Maximum Depth of Binary Tree

Base case: `if root == nil { return 0 }`. Đệ quy trả về `1 + max(MaxDepth(root.Left), MaxDepth(root.Right))`.
