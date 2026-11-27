# Hint 3 (Golang Hints) — LC 283 — Move Zeroes

Các thành phần Golang nên dùng:
- Multi-assignment swap chuẩn Go: `nums[slow], nums[fast] = nums[fast], nums[slow]`.
- Nếu `slow != fast` mới swap để giảm thao tác ghi bộ nhớ không cần thiết.
