# Hint 2 — LC 33 — Search in Rotated Sorted Array

Kiểm tra `nums[left] <= nums[mid]` để biết nửa trái có đang tăng dần không. Nếu nửa trái tăng dần và `target` nằm trong `[nums[left], nums[mid])` thì thu về trái (`right = mid - 1`), ngược lại sang phải (`left = mid + 1`). Tương tự cho nửa phải.
