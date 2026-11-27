# Hint 2 — LC 437 — Path Sum III

Duy trì `prefixCount := map[int]int{0: 1}`. Khi vào `node`: `curr += node.Val`, cộng `ans += prefixCount[curr - targetSum]`, tăng `prefixCount[curr]++`, đệ quy xuống trái/phải, và **nhớ Backtrack (`prefixCount[curr]--`)** khi rời khỏi node để không ảnh hưởng nhánh khác!
