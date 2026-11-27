# Hint 3 (Golang Hints) — LC 2542 — Maximum Subsequence Score

Các thành phần Golang nên dùng:
- `slices.SortFunc(pairs, func(a, b pair) int { return cmp.Compare(b.n2, a.n2) })` (Go 1.21+).
- `container/heap` giữ Min-Heap kích thước `k` và ép `int64` khi tính tích.
