# Hint 2 — LC 162 — Find Peak Element

Dùng `l = 0, r = len(nums) - 1`. Lặp `for l < r`: tính `mid = l + (r-l)/2`. Nếu `nums[mid] < nums[mid+1]` thì `l = mid + 1`; ngược lại `r = mid`. Cuối cùng trả về `l`.
