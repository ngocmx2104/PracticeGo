# Hint 3 (Golang Hints) — LC 72 — Edit Distance

Các thành phần Golang nên dùng:
- Go 1.21+ hỗ trợ hàm `min` biến thiên nhiều tham số: `1 + min(dp[i-1][j], dp[i][j-1], dp[i-1][j-1])`!
