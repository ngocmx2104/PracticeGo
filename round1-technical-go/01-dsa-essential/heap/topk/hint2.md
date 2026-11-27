# Hint 2 — LC 347 — Top K Frequent Elements

Cách Bucket Sort O(n): tạo mảng `buckets := make([][]int, len(nums)+1)` với chỉ số là tần suất xuất hiện, rồi duyệt từ tần suất cao nhất xuống thấp nhất lấy đủ `k` phần tử.
