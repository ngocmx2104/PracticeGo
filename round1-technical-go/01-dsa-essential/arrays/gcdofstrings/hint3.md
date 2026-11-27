# Hint 3 (Golang Hints) — LC 1071 — Greatest Common Divisor of Strings

Các thành phần Golang nên dùng:
- Kiểm tra nhanh: `if str1+str2 != str2+str1 { return "" }`.
- Thuật toán Euclid tìm GCD: `for b != 0 { a, b = b, a%b }`.
- Cắt chuỗi kết quả: `return str1[:gcdLen]` (O(1) zero-copy slice string trong Go).
