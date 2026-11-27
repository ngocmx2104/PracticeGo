# Hint 3 (Golang Hints) — LC 53 — Maximum Subarray (Kadane)

Các thành phần Golang nên dùng:
- Hàm built-in `max(a, b)` (có sẵn từ Go 1.21+): `curr = max(x, curr+x)`.
- Early return nếu `len(nums) == 0`.
