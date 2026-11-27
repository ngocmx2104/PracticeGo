# Hint 3 (Golang Hints) — LC 1657 — Determine if Two Strings Are Close

Các thành phần Golang nên dùng:
- Mảng cố định trên stack `[26]int` (không alloc Heap như `map[rune]int`!).
- `slices.Sort(c1[:])` và `slices.Sort(c2[:])`, sau đó so sánh trực tiếp `c1 == c2` (trong Go, 2 array cùng kích thước `[26]int` so sánh trực tiếp bằng `==` được!).
