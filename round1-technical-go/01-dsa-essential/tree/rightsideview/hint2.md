# Hint 2 — LC 199 — Binary Tree Right Side View

Cách 1 (BFS): Duyệt theo tầng, phần tử cuối cùng (`i == levelSize - 1`) của mỗi tầng chính là giá trị cần lấy. Cách 2 (DFS): Duyệt `Root -> Right -> Left` kèm biến `depth`; node đầu tiên chạm tới `depth == len(res)` sẽ được thêm vào `res`.
