# Hint 2 — LC 2462 — Total Cost to Hire K Workers

Dùng 2 con trỏ `l = 0, r = len(costs)-1`. Đẩy tối đa `candidates` phần tử từ trái vào `leftH`, và tối đa `candidates` phần tử còn lại (`l <= r`) từ phải vào `rightH`. Lặp `k` lần: so sánh đỉnh 2 heap (nếu bằng nhau chọn `leftH`), cộng vào `total` và bổ sung thêm 1 người mới từ phía tương ứng nếu `l <= r`.
