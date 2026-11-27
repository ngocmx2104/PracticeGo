# Hint 2 — LC 62 — Unique Paths

Tối ưu không gian xuống 1 hàng `dp := make([]int, n)` khởi tạo toàn `1`. Lặp `m - 1` hàng tiếp theo: với `c` từ `1..n-1`, `dp[c] += dp[c-1]`. Trả về `dp[n-1]`.
