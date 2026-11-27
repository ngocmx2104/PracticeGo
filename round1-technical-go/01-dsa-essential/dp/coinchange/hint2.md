# Hint 2 — LC 322 — Coin Change

Khởi tạo mảng `dp` kích thước `amount + 1` với giá trị vô cực `amount + 1`, riêng `dp[0] = 0`. Với mỗi `x` từ `1..amount`, duyệt qua `coins`: `dp[x] = min(dp[x], dp[x-c]+1)`.
