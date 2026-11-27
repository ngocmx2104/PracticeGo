# Hint 2 — LC 1732 — Find the Highest Altitude

Khởi tạo `alt = 0`, `best = 0` (vì luôn bắt đầu tại độ cao 0). Duyệt `g` trong `gain`: `alt += g`, `best = max(best, alt)`. O(n) time, O(1) space.
