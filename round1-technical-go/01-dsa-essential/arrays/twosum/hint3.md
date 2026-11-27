# Hint 3 (Golang Hints) — LC 1 — Two Sum

Các thành phần Golang nên dùng:
- `make(map[int]int, len(nums))`: cấp phát trước dung lượng map để tránh rehash nhiều lần.
- Comma-ok idiom: `if j, ok := seen[target-n]; ok { return []int{j, i} }`.
