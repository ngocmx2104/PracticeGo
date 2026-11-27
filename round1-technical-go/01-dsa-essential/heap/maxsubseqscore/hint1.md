# Hint 1 — LC 2542 — Maximum Subsequence Score

Công thức điểm là `(tổng k phần tử nums1) * min(k phần tử nums2)`. Nếu ta cố định giá trị `min(nums2)` bằng cách **sort giảm dần theo `nums2`**, thì với mỗi phần tử mới thêm vào, ta chỉ cần giữ lại top `k` số lớn nhất của `nums1`!
