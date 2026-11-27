# Hint 2 — LC 605 — Can Place Flowers

Với mỗi vị trí `i`, nếu `flowerbed[i] == 0` và `(i == 0 || flowerbed[i-1] == 0)` và `(i == len-1 || flowerbed[i+1] == 0)`, gán `flowerbed[i] = 1` và giảm `n--`. Có thể `return true` sớm ngay khi `n <= 0`.
