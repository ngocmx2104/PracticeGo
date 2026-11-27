# Hint 3 (Golang Hints) — LC 200 — Number of Islands

Các thành phần Golang nên dùng:
- Closure `var dfs func(r, c int)` ngay trong `NumIslands` để dùng chung `grid`, `rows`, `cols` mà không phải truyền nhiều tham số.
