# Hint 3 (Golang Hints) — LC 872 — Leaf-Similar Trees

Các thành phần Golang nên dùng:
- `slices.Equal(l1, l2)` (từ Go 1.21+) thay cho `reflect.DeepEqual` để so sánh `[]int` nhanh và không dùng reflection!
