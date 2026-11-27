# Hint 3 (Golang Hints) — LC 208 — Implement Trie (Prefix Tree)

Các thành phần Golang nên dùng:
- Dùng `[26]*trieNode` (mảng cố định) thay vì `map[byte]*trieNode` để nhanh hơn nhiều và tránh alloc map cho từng node.
