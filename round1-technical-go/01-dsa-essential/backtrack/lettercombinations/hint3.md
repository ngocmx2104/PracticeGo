# Hint 3 (Golang Hints) — LC 17 — Letter Combinations of a Phone Number

Các thành phần Golang nên dùng:
- Bảng ánh xạ cố định `var phone = [10]string{"", "", "abc", "def", "ghi", "jkl", "mno", "pqrs", "tuv", "wxyz"}`.
- Ghi thẳng `buf[idx] = letters[i]` rồi `res = append(res, string(buf))` khi `idx == len(digits)`.
