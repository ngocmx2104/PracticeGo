# Hint 1 — LC 2462 — Total Cost to Hire K Workers

Mỗi lượt ta chỉ cần biết người rẻ nhất trong `candidates` người ở đầu trái và `candidates` người ở cuối phải. Dùng 2 Min-Heap cho 2 đầu để cập nhật O(log candidates) mỗi lượt thuê.
