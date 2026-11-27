# Hint 2 — LC 1268 — Search Suggestions System

Sort `products`. Với mỗi ký tự gõ thêm tạo thành `prefix`: dùng Binary Search (`sort.SearchStrings`) tìm vị trí đầu tiên `idx` >= `prefix`, rồi kiểm tra tối đa 3 phần tử `idx, idx+1, idx+2` xem có thỏa `strings.HasPrefix(products[j], prefix)` không.
