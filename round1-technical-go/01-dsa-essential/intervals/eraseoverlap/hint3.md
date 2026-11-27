# Hint 3 (Golang Hints) — LC 435 — Non-overlapping Intervals

Các thành phần Golang nên dùng:
- `slices.SortFunc(intervals, func(a, b []int) int { return cmp.Compare(a[1], b[1]) })` (Go 1.21+).
