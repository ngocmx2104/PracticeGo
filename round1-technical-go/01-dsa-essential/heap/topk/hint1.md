# Hint 1 — LC 347 — Top K Frequent Elements

Đếm tần suất bằng Hash Map trước. Sau đó không cần sort toàn bộ O(n log n); có thể dùng Min-Heap kích thước `k` hoặc **Bucket Sort** theo tần suất.
