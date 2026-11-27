# Hint 2 — LC 1372 — Longest ZigZag Path in a Binary Tree

Viết `dfs(node *TreeNode, goLeft bool, steps int)`: cập nhật `best = max(best, steps)`. Nếu `goLeft` thì nhánh `node.Right` đi tiếp `steps+1` (lần tới `goLeft=false`), còn nhánh `node.Left` reset thành `1` (`goLeft=true`).
