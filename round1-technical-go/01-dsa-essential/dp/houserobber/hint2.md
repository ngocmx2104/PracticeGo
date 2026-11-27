# Hint 2 — LC 198 — House Robber

Công thức chuyển trạng thái: `curr = max(prev1, prev2 + num)`. Chỉ cần 2 biến `prev2, prev1 := 0, 0` duyệt qua `nums`. O(n) time, O(1) space.
