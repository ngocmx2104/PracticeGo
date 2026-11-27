# Hint 2 — LC 399 — Evaluate Division

Xây dựng `adj := map[string]map[string]float64`. Với mỗi query `(src, dst)`: nếu một trong hai không có trong `adj` trả `-1.0`; nếu `src == dst` trả `1.0`; ngược lại chạy DFS/BFS kèm `visited := map[string]bool{}` để tìm tích trọng số.
