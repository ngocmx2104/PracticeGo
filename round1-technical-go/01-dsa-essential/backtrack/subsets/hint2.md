# Hint 2 — LC 78 — Subsets

Dùng đệ quy `dfs(start int)` ghi lại `path` ở MỌI bước vào `res`, rồi lặp `i` từ `start` đến `len(nums)-1`: thêm `nums[i]`, gọi `dfs(i+1)`, và pop `nums[i]`.
