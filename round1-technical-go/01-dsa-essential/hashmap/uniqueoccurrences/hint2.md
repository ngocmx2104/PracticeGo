# Hint 2 — LC 1207 — Unique Number of Occurrences

Bước 1: Dùng `count := make(map[int]int)` đếm tần suất. Bước 2: Dùng `seen := make(map[int]bool, len(count))` duyệt `for _, freq := range count`; nếu `seen[freq]` đã tồn tại -> `return false`.
