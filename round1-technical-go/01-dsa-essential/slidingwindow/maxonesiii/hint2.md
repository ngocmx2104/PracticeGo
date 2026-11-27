# Hint 2 — LC 1004 — Max Consecutive Ones III

Dùng 2 con trỏ `left`, `right` và biến `zeros`. Mở rộng `right`: nếu `nums[right] == 0` thì `zeros++`. Khi `zeros > k`, thu hẹp `left++` (giảm `zeros--` nếu `nums[left] == 0`). Cập nhật `best = max(best, right-left+1)`.
