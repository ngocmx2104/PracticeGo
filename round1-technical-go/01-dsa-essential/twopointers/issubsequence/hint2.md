# Hint 2 — LC 392 — Is Subsequence

Mỗi khi `s[i] == t[j]` thì tăng cả `i` và `j`; ngược lại chỉ tăng `j`. Kết thúc vòng lặp kiểm tra `i == len(s)`. Edge case: `s == ""` luôn trả `true`.
