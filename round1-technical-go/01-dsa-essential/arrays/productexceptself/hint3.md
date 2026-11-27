# Hint 3 (Golang Hints) — LC 238 — Product of Array Except Self

Các thành phần Golang nên dùng:
- `ans := make([]int, len(nums))` (output slice không tính là extra space theo chuẩn đề).
- Chạy vòng lặp `for i := range nums` cho prefix và `for i := len(nums) - 1; i >= 0; i--` cho suffix.
