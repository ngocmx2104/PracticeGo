# Hint 2 — LC 338 — Counting Bits

Tạo `ans := make([]int, n+1)`. Với `i` từ `1..n`: `ans[i] = ans[i>>1] + (i & 1)`. O(n) time!
