# Hint 1 — LC 162 — Find Peak Element

Đề bài đảm bảo `nums[-1] = nums[n] = -infinity`. Nếu `nums[mid] < nums[mid+1]`, bên phải đang đi lên nên chắc chắn tồn tại ít nhất 1 đỉnh ở phía `[mid+1 .. right]`!
