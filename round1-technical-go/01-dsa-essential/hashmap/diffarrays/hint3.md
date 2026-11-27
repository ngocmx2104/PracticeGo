# Hint 3 (Golang Hints) — LC 2215 — Find the Difference of Two Arrays

Các thành phần Golang nên dùng:
- Idiomatic Set trong Go: `map[int]struct{}` (không tốn thêm bộ nhớ cho value) hoặc `map[int]bool`.
- Trả về `[][]int{diff1, diff2}` (nhớ khởi tạo `diff1 := []int{}` thay vì `nil` nếu test so sánh slice rỗng).
