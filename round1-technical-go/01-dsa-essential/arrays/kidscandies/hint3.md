# Hint 3 (Golang Hints) — LC 1431 — Kids With the Greatest Number of Candies

Các thành phần Golang nên dùng:
- `slices.Max(candies)` (package `slices` từ Go 1.21+) để lấy giá trị lớn nhất trong 1 dòng.
- `make([]bool, len(candies))` để pre-allocate slice kết quả, tránh `append` cấp phát lại.
