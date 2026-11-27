# Hint 3 (Golang Hints) — LC 78 — Subsets

Các thành phần Golang nên dùng:
- **Cực kỳ quan trọng:** Dùng `slices.Clone(path)` (Go 1.21+) hoặc `append([]int(nil), path...)` khi thêm vào `res` để không bị lỗi dùng chung backing array.
