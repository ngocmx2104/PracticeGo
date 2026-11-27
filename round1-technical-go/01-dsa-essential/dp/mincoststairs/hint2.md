# Hint 2 — LC 746 — Min Cost Climbing Stairs

Dùng 2 biến `prev2, prev1 := 0, 0`. Với `i` từ `2` tới `len(cost)`: `curr := min(prev1 + cost[i-1], prev2 + cost[i-2])`, rồi trượt `prev2, prev1 = prev1, curr`. O(n) time, O(1) space.
