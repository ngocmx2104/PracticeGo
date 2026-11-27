# Hint 1 — LC 1143 — Longest Common Subsequence

Xét cặp ký tự cuối `text1[i-1]` và `text2[j-1]`: nếu giống nhau thì nối thêm +1 vào LCS của `i-1, j-1`; nếu khác nhau thì lấy max của việc bỏ 1 ký tự ở `text1` hoặc `text2`.
