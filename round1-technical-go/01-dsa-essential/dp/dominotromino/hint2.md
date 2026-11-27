# Hint 2 — LC 790 — Domino and Tromino Tiling

Gọi `full[i]` là số cách lát kín `2 x i`, `part[i]` là số cách lát `2 x i` bị hở 1 ô ở cột `i`. Ta có: `full[i] = full[i-1] + full[i-2] + 2*part[i-1]` và `part[i] = part[i-1] + full[i-2]` (chia dư `1e9 + 7`). Hoặc rút gọn: `dp[n] = (2*dp[n-1] + dp[n-3]) % mod`.
