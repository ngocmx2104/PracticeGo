# Hint 2 — LC 875 — Koko Eating Bananas

Với mỗi tốc độ thử `mid`: tổng số giờ cần ăn là tổng của `ceil(pile / mid)` = `(pile + mid - 1) / mid`. Nếu `hours <= h`, thử giảm tốc độ (`r = mid`), ngược lại tăng (`l = mid + 1`).
