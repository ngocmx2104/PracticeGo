# Hint 2 — LC 72 — Edit Distance

Khởi tạo hàng 0 là `0..n`, cột 0 là `0..m`. Nếu `word1[i-1] == word2[j-1]` thì `dp[i][j] = dp[i-1][j-1]`; ngược lại `dp[i][j] = 1 + min(dp[i-1][j], dp[i][j-1], dp[i-1][j-1])`.
