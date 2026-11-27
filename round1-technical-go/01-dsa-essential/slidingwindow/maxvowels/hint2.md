# Hint 2 — LC 1456 — Maximum Number of Vowels in a Substring of Given Length

Khi trượt `i` từ `k` trở đi: cộng `isVowel(s[i])`, trừ `isVowel(s[i-k])`. Nếu đạt đúng bằng `k` thì có thể `return k` ngay lập tức.
