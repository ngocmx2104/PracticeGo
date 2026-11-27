# Hint 3 (Golang Hints) — LC 450 — Delete Node in a BST

Các thành phần Golang nên dùng:
- Viết vòng lặp nhỏ `curr := root.Right; for curr.Left != nil { curr = curr.Left }` để tìm Inorder Successor.
