# Hint 3 (Golang Hints) — LC 345 — Reverse Vowels of a String

Các thành phần Golang nên dùng:
- `b := []byte(s)` (vì đề chỉ dùng ký tự ASCII) và `return string(b)`.
- Viết helper `isVowel(c byte) bool` dùng `switch c { case 'a','e','i','o','u','A','E','I','O','U': return true }` (nhanh hơn `strings.ContainsRune` vì không alloc).
