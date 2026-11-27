# Hint 2 — LC 450 — Delete Node in a BST

Khi có đủ 2 con: tìm **Inorder Successor** (node nhỏ nhất bên nhánh phải: đi hết sang `Left` của `root.Right`). Chép `root.Val = succ.Val`, sau đó đệ quy `root.Right = DeleteNode(root.Right, succ.Val)` để xóa node thế chỗ.
