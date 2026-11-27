# Hint 2 — LC 2300 — Successful Pairs of Spells and Potions

Sort `potions`. Với mỗi `s` trong `spells`, tìm chỉ số đầu tiên `idx` sao cho `int64(s) * int64(potions[idx]) >= success` (hoặc tính ngưỡng `need := (success + int64(s) - 1) / int64(s)`), rồi kết quả là `len(potions) - idx`.
