# Hint 3 (Golang Hints) — LC 875 — Koko Eating Bananas

Các thành phần Golang nên dùng:
- `slices.Max(piles)` (Go 1.21+) để lấy cận trên `r`.
- Có thể dùng `sort.Search(maxPile, ...)` hoặc vòng `for l < r` với công thức làm tròn lên `(p + mid - 1) / mid`.
