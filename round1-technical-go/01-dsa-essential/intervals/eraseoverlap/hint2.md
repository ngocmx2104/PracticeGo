# Hint 2 — LC 435 — Non-overlapping Intervals

Sort `intervals` tăng dần theo **điểm kết thúc `interval[1]`**. Giữ `prevEnd = intervals[0][1]`. Nếu khoảng tiếp theo có `start < prevEnd` -> bị chồng lấn -> `removed++` (bỏ khoảng mới này); ngược lại cập nhật `prevEnd = end`.
