# Hint 2 — LC 547 — Number of Provinces

Dùng `visited := make([]bool, n)`. Duyệt `i` từ `0..n-1`: nếu `!visited[i]`, tăng `provinces++` rồi chạy DFS/BFS đánh dấu toàn bộ thành phố nối thông với `i` (hoặc dùng Disjoint Set Union).
