# Hint 2 — LC 374 — Guess Number Higher or Lower

Nếu `guess(mid) == 0` trả `mid`; nếu `< 0` (số bí mật nhỏ hơn `mid`) thì `right = mid - 1`; ngược lại `left = mid + 1`.
