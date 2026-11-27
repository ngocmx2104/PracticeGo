# Hint 2 — LC 206 — Reverse Linked List

Khởi tạo `var prev *ListNode`, `curr := head`. Trong vòng `for curr != nil`: `next := curr.Next; curr.Next = prev; prev = curr; curr = next`. Trả về `prev`. O(n) time, O(1) space.
