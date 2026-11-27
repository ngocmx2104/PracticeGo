# Hint 2 — LC 901 — Online Stock Span

Dùng Monotonic Stack lưu cặp `{price, span}`. Khi `Next(price)` được gọi: khởi tạo `span = 1`, lặp `for len(stack) > 0 && stack[top].price <= price` để cộng `span += stack[top].span` và pop, sau đó đẩy `{price, span}` vào stack và trả về `span`.
