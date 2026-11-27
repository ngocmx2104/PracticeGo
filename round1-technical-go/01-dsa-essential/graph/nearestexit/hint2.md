# Hint 2 — LC 1926 — Nearest Exit from Entrance in Maze

Đẩy `entrance` vào queue và đánh dấu ngay thành `'+'` (để không quay lại). Mỗi bước BFS kiểm tra các ô lân cận `'.'`: nếu ô đó nằm ở biên (`r == 0 || r == rows-1 || c == 0 || c == cols-1`) thì trả về `steps + 1` ngay lập tức!
