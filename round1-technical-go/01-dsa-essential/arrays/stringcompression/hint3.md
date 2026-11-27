# Hint 3 (Golang Hints) — LC 443 — String Compression

Các thành phần Golang nên dùng:
- `strconv.AppendInt(chars[:write], int64(count), 10)` hoặc `strconv.Itoa(count)` rồi lặp qua các ký tự của chuỗi số.
- Ví dụ gọn: `for _, d := range []byte(strconv.Itoa(count)) { chars[write] = d; write++ }`.
