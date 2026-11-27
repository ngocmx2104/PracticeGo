# Hint 2 — LC 283 — Move Zeroes

Duy trì con trỏ `slow = 0`. Duyệt `fast` từ `0` đến hết: nếu `nums[fast] != 0`, hoán đổi `nums[slow], nums[fast] = nums[fast], nums[slow]` và tăng `slow++`. Độ phức tạp: O(n) time, O(1) space.
