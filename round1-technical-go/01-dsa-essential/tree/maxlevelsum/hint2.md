# Hint 2 — LC 1161 — Maximum Level Sum of a Binary Tree

Lưu ý tầng đánh số từ **1** (không phải 0), và nếu có nhiều tầng cùng đạt tổng lớn nhất thì giữ tầng **nhỏ nhất** (dùng dấu `>` nghiêm ngặt khi cập nhật `maxSum`). Giá trị node có thể âm nên khởi tạo `maxSum = math.MinInt`.
