# Hint 2 — LC 1137 — N-th Tribonacci Number

Xử lý `n == 0 -> 0`, `n <= 2 -> 1`. Dùng 3 biến `a, b, c := 0, 1, 1` lặp từ `3..n`: `a, b, c = b, c, a+b+c`. O(n) time, O(1) space.
