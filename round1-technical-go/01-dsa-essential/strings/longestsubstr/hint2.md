# Hint 2 — LC 3 — Longest Substring Without Repeating Characters

Khi gặp ký tự `ch` đã từng xuất hiện ở `prevIdx >= left`, cập nhật `left = prevIdx + 1` (lưu ý không được lùi `left` về phía sau!).
