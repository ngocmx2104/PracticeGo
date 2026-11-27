# Hint 3 (Golang Hints) — LC 1004 — Max Consecutive Ones III

Các thành phần Golang nên dùng:
- Mẹo không cần `for zeros > k` (giữ nguyên kích thước cửa sổ max): dùng `if zeros > k` tăng `left++` cùng tốc độ `right`, nhưng `for zeros > k` dễ đọc và rõ ràng hơn khi phỏng vấn.
