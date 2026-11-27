# Hint 1 — LC 72 — Edit Distance

Xây dựng bảng `dp[i][j]` là số bước biến đổi `word1[:i]` thành `word2[:j]`. Ba thao tác Insert, Delete, Replace tương ứng với 3 ô lân cận `(i, j-1)`, `(i-1, j)`, `(i-1, j-1)`.
