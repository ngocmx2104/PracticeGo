# Hint 2 — LC 53 — Maximum Subarray (Kadane)

Thuật toán Kadane: duy trì `curr = nums[0]` và `best = nums[0]`. Với mỗi `x` từ `nums[1:]`, cập nhật `curr = max(x, curr + x)` và `best = max(best, curr)`. Chú ý trường hợp mảng toàn số âm -> không khởi tạo `best = 0`!
