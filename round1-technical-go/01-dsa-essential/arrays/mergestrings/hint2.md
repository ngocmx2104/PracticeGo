# Hint 2 — LC 1768 — Merge Strings Alternately

Ở mỗi bước `i`, nếu `i < len(word1)` thì ghi `word1[i]`, nếu `i < len(word2)` thì ghi `word2[i]`. Không cần tách xử lý phần dư riêng nếu lặp tới `maxLen`. Độ phức tạp: O(n + m) time, O(n + m) space.
