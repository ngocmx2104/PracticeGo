# Hint 2 — LC 643 — Maximum Average Subarray I

Tính tổng `k` phần tử đầu tiên. Với `i` từ `k` đến `len(nums)-1`, cập nhật `sum += nums[i] - nums[i-k]` và lấy `maxSum = max(maxSum, sum)`. Cuối cùng mới chia `float64(maxSum) / float64(k)`.
