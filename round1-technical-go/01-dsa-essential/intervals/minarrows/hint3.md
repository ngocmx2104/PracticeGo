# Hint 3 (Golang Hints) — LC 452 — Minimum Number of Arrows to Burst Balloons

Các thành phần Golang nên dùng:
- `slices.SortFunc(points, func(a, b []int) int { return cmp.Compare(a[1], b[1]) })` (dùng `cmp.Compare` an toàn trước tràn số khi tọa độ có giá trị `math.MinInt32` / `math.MaxInt32` — bẫy kinh điển nếu viết `a[1] - b[1]`!).
