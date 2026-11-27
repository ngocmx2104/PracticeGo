# Hint 2 — LC 1143 — Longest Common Subsequence

Bảng `dp[i][j]` kích thước `(m+1) x (n+1)` (hoặc tối ưu 1D giữ 2 hàng). Nếu `text1[i-1] == text2[j-1]` -> `dp[i][j] = dp[i-1][j-1] + 1`; ngược lại -> `max(dp[i-1][j], dp[i][j-1])`.
