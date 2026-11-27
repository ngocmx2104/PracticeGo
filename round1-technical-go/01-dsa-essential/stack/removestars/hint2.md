# Hint 2 — LC 2390 — Removing Stars From a String

Duyệt từng byte của `s`: nếu `c == '*'` thì pop 1 byte khỏi `stack` (`stack = stack[:len(stack)-1]`), ngược lại thì `stack = append(stack, c)`.
