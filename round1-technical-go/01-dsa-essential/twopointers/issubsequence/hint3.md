# Hint 3 (Golang Hints) — LC 392 — Is Subsequence

Các thành phần Golang nên dùng:
- Duyệt byte thuần `s[i] == t[j]` (O(n) time, O(1) space).
- Early exit ngay trong vòng lặp: `for i < len(s) && j < len(t)`. Trả về `i == len(s)`.
