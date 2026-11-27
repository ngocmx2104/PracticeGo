# Hint 3 (Golang Hints) — LC 374 — Guess Number Higher or Lower

Các thành phần Golang nên dùng:
- `mid := l + (r-l)/2` để tránh integer overflow khi `n` tiến gần `math.MaxInt32`.
