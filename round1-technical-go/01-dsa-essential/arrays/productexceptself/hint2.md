# Hint 2 — LC 238 — Product of Array Except Self

Không cần 2 mảng `prefix` và `suffix` riêng. Lượt 1 (trái -> phải): lưu `prefix` vào thẳng mảng `ans[i]`. Lượt 2 (phải -> trái): dùng 1 biến `suffix = 1`, nhân `ans[i] *= suffix` rồi `suffix *= nums[i]`. O(n) time, O(1) extra space.
