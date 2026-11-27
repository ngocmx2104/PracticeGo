# Hint 2 — LC 1448 — Count Good Nodes in Binary Tree

Hàm đệ quy `dfs(node *TreeNode, maxSoFar int) int`: nếu `node.Val >= maxSoFar` thì đếm `+1` và cập nhật `maxSoFar = node.Val`, sau đó cộng tiếp kết quả hai nhánh con.
