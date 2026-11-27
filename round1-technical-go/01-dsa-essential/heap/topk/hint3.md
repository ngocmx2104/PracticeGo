# Hint 3 (Golang Hints) — LC 347 — Top K Frequent Elements

Các thành phần Golang nên dùng:
- `freq := make(map[int]int, len(nums))` + `buckets := make([][]int, len(nums)+1)` (hoặc `container/heap`).
