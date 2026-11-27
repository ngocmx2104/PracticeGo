# Hint 2 — LC 739 — Daily Temperatures

Dùng **Decreasing Monotonic Stack** lưu **chỉ số ngày `i`** (chứ không chỉ lưu nhiệt độ!). Khi `temperatures[i] > temperatures[stack.top]`, pop `prevIdx` ra và gán `ans[prevIdx] = i - prevIdx`.
