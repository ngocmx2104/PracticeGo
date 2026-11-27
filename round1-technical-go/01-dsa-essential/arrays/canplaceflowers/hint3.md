# Hint 3 (Golang Hints) — LC 605 — Can Place Flowers

Các thành phần Golang nên dùng:
- Early return: `if n <= 0 { return true }`.
- Tránh mutate slice gốc nếu không cần thiết hoặc nếu đề cho phép sửa in-place thì gán `flowerbed[i] = 1` và nhảy `i++` thêm 1 bước để bỏ qua ô kế bên.
