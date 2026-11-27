# Hint 2 — LC 1318 — Minimum Flips to Make a OR b Equal to c

Với mỗi bit cuối (`ba = a & 1`, `bb = b & 1`, `bc = c & 1`): nếu `bc == 1` mà `(ba | bb) == 0` -> cần lật 1 bit; nếu `bc == 0` -> cần lật cả `ba` và `bb` nếu chúng bằng 1 (`flips += ba + bb`). Sau đó dịch phải `a >>= 1; b >>= 1; c >>= 1`.
