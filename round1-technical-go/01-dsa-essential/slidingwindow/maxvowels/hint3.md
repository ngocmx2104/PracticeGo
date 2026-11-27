# Hint 3 (Golang Hints) — LC 1456 — Maximum Number of Vowels in a Substring of Given Length

Các thành phần Golang nên dùng:
- Viết hàm nhỏ `vowelBit(c byte) int` trả về `1` nếu là `'a','e','i','o','u'`, ngược lại `0` -> logic cửa sổ trượt chỉ còn 1 dòng `cur += vowelBit(s[i]) - vowelBit(s[i-k])`.
