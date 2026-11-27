# Hint 3 (Golang Hints) — LC 1768 — Merge Strings Alternately

Các thành phần Golang nên dùng:
- `strings.Builder`: `var b strings.Builder` kèm `b.Grow(len(word1) + len(word2))` để cấp phát bộ nhớ 1 lần duy nhất.
- `b.WriteByte(word1[i])` và cuối cùng trả `b.String()`. Tránh dùng `res += ...` vì tạo nhiều garbage trên Heap.
