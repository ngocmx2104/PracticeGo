# Hint 3 (Golang Hints) — LC 20 — Valid Parentheses

Các thành phần Golang nên dùng:
- Dùng `stack := make([]byte, 0, len(s))` làm stack thay vì `container/list` (tránh pointer chasing & GC overhead).
- Pop: `top := stack[len(stack)-1]; stack = stack[:len(stack)-1]`.
