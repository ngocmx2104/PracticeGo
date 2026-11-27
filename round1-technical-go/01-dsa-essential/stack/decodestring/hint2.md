# Hint 2 — LC 394 — Decode String

Dùng 2 stack: `countStack []int` và `strStack []string` (hoặc 1 stack struct `{prev string; k int}`). Gặp số -> tích lũy `k = k*10 + int(c-'0')`; gặp `'['` -> đẩy `(cur, k)` vào stack rồi reset `cur = "", k = 0`; gặp `']'` -> pop `(prev, rep)` và gán `cur = prev + strings.Repeat(cur, rep)`.
