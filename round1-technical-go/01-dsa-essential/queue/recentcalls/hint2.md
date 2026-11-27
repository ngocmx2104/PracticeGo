# Hint 2 — LC 933 — Number of Recent Calls

Dùng Queue (FIFO): khi gọi `Ping(t)`, đẩy `t` vào cuối queue, sau đó lặp `for len(q) > 0 && q[0] < t-3000` để bỏ đầu queue (`q = q[1:]`), rồi trả về `len(q)`.
