# Hint 2 — LC 2095 — Delete the Middle Node of a Linked List

Xử lý edge case: `if head == nil || head.Next == nil { return nil }`. Dùng `slow := head`, `fast := head.Next.Next`: mỗi bước `slow` đi 1, `fast` đi 2. Khi `fast == nil || fast.Next == nil`, `slow.Next` chính là node giữa -> `slow.Next = slow.Next.Next`.
