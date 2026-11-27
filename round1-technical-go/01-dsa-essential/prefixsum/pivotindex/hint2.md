# Hint 2 — LC 724 — Find Pivot Index

`rightSum = totalSum - leftSum - nums[i]`. Kiểm tra `leftSum == rightSum` TRƯỚC khi cộng `leftSum += nums[i]`. Nếu chạy hết không thấy, trả về `-1`.
