# Hint 3 (Golang Hints) — LC 2352 — Equal Row and Column Pairs

Các thành phần Golang nên dùng:
- Dùng `strings.Builder` + `strconv.Itoa(v)` + `b.WriteByte(',')` để tạo key an toàn cho cả hàng và cột.
- Hoặc dùng `fmt.Sprint(row)` tuy hơi chậm hơn nhưng cực ngắn khi phỏng vấn.
