# Hint 2 — LC 334 — Increasing Triplet Subsequence

Khởi tạo `first = math.MaxInt`, `second = math.MaxInt`. Duyệt từng `n`: nếu `n <= first` thì `first = n`; else if `n <= second` thì `second = n`; else (tức `n > second > first`) -> `return true`! (Lưu ý dùng `<=` để không nhận phần tử bằng nhau).
