# Hint 2 — LC 735 — Asteroid Collision

Dùng stack lưu các viên còn sống. Khi `ast < 0`, dùng vòng lặp `for len(stack) > 0 && stack[len(stack)-1] > 0`: nếu `top < -ast` thì pop `top` và tiếp tục; nếu `top == -ast` thì pop `top` và đánh dấu `ast` cũng nổ (`alive = false`); nếu `top > -ast` thì `ast` nổ (`alive = false`).
