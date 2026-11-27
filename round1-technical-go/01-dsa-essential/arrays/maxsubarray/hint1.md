# Hint 1 — LC 53 — Maximum Subarray (Kadane)

Tại mỗi vị trí `i`, tổng lớn nhất của mảng con kết thúc đúng tại `i` chỉ phụ thuộc vào: hoặc nối tiếp mảng con tốt nhất trước đó (`curr + nums[i]`), hoặc bắt đầu lại từ chính `nums[i]`.
