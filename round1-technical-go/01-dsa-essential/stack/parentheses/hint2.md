# Hint 2 — LC 20 — Valid Parentheses

Dùng stack lưu các dấu mở (hoặc đẩy dấu đóng tương ứng vào stack khi gặp dấu mở!). Khi gặp dấu đóng, kiểm tra stack rỗng hoặc đỉnh stack không khớp -> `return false`. Cuối cùng kiểm tra `len(stack) == 0`.
