# Hint 2 — LC 1493 — Longest Subarray of 1's After Deleting One Element

Dùng sliding window với `zeros <= 1`. Kết quả là `max(best, right - left)` (lưu ý `right - left` thay vì `right - left + 1` vì luôn phải bỏ đi 1 phần tử).
