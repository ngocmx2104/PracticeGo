# Hint 2 — LC 994 — Rotting Oranges

Đếm trước `fresh` (số ô `1`). Nếu `fresh == 0` trả về `0` ngay. Mỗi vòng BFS xử lý hết 1 phút (`levelSize`), biến ô `1` thành `2`, giảm `fresh--`, tăng `minutes++`. Cuối cùng nếu `fresh > 0` trả `-1`, ngược lại trả `minutes`.
