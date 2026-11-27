# Hint 3 (Golang Hints) — LC 1679 — Max Number of K-Sum Pairs

Các thành phần Golang nên dùng:
- Cách 1 (Sort): `slices.Sort(nums)` (Go 1.21+), rồi `l, r := 0, len(nums)-1`.
- Cách 2 (Map): `freq := make(map[int]int, len(nums))`.
