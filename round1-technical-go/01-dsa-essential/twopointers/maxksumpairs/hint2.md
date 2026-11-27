# Hint 2 — LC 1679 — Max Number of K-Sum Pairs

Với Hash Map: khi gặp `x`, nếu `freq[k-x] > 0` thì tăng `ops++` và giảm `freq[k-x]--`; ngược lại mới tăng `freq[x]++`. Với Sort + 2 con trỏ: tốn O(1) space nếu được phép sửa mảng.
