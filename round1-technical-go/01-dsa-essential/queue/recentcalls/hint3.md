# Hint 3 (Golang Hints) — LC 933 — Number of Recent Calls

Các thành phần Golang nên dùng:
- `type RecentCounter struct { q []int }`.
- *Lưu ý Production Go:* `q = q[1:]` nhiều lần có thể giữ backing array cũ, nhưng với sliding window 3000ms có kích thước giới hạn thì rất nhanh; hoặc dùng ring buffer / reset slice khi rỗng.
