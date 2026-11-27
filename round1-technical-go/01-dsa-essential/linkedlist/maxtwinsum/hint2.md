# Hint 2 — LC 2130 — Maximum Twin Sum of a Linked List

Bước 1: Dùng `slow`/`fast` tìm điểm giữa. Bước 2: Đảo ngược từ `slow` (giống LC 206). Bước 3: Duyệt đồng thời `p1 := head`, `p2 := prev` tính `max(best, p1.Val + p2.Val)`. O(n) time, O(1) space.
