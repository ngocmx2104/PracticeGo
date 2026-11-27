# Hint 3 (Golang Hints) — LC 151 — Reverse Words in a String

Các thành phần Golang nên dùng:
- `strings.Fields(s)`: tự động tách từ theo mọi khoảng trắng liên tiếp và bỏ sạch khoảng trắng đầu/cuối!
- `slices.Reverse(words)` (Go 1.21+).
- `strings.Join(words, " ")`.
