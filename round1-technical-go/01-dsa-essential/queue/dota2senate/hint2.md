# Hint 2 — LC 649 — Dota2 Senate

Dùng 2 Queue `rad` và `dir` lưu **chỉ số vị trí** ban đầu của các `'R'` và `'D'`. Mỗi bước lấy `r = rad[0]`, `d = dir[0]` (pop cả hai): người có chỉ số nhỏ hơn thắng vòng này và được xếp lại vào cuối hàng đợi của phe mình với chỉ số `min(r, d) + len(senate)` để đợi sang vòng sau.
