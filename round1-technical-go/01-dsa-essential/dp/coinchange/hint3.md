# Hint 3 (Golang Hints) — LC 322 — Coin Change

Các thành phần Golang nên dùng:
- `dp := make([]int, amount+1)` + built-in `min(dp[x], dp[x-c]+1)`. Cuối cùng nếu `dp[amount] > amount` thì trả `-1`.
