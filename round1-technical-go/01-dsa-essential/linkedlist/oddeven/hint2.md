# Hint 2 — LC 328 — Odd Even Linked List

Kiểm tra `if head == nil { return nil }`. `odd := head`, `even := head.Next`, `evenHead := even`. Lặp `for even != nil && even.Next != nil`: `odd.Next = even.Next; odd = odd.Next; even.Next = odd.Next; even = even.Next`. Cuối cùng `odd.Next = evenHead`.
