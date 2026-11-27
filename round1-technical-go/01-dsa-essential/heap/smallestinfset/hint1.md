# Hint 1 — LC 2336 — Smallest Number in Infinite Set

Bạn không thể lưu vô hạn số vào bộ nhớ! Chỉ cần 1 biến `cur = 1` đại diện cho dãy `{cur, cur+1, cur+2...}` chưa từng bị pop, cộng thêm một Min-Heap cho các số nhỏ hơn `cur` được `AddBack` lại.
