# Hint 3 (Golang Hints) — LC 700 — Search in a Binary Search Tree

Các thành phần Golang nên dùng:
- Vòng lặp `for root != nil`: `if val < root.Val { root = root.Left } else if val > root.Val { root = root.Right } else { return root }`.
