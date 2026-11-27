# Hint 2 — LC 452 — Minimum Number of Arrows to Burst Balloons

Sau khi sort theo `p[1]`, đặt `arrowPos = points[0][1]`, `arrows = 1`. Nếu quả bóng tiếp theo có `p[0] > arrowPos` -> mũi tên cũ không chạm tới -> bắn thêm mũi tên mới `arrows++` tại `arrowPos = p[1]`.
