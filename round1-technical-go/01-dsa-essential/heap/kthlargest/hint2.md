# Hint 2 — LC 215 — Kth Largest Element in an Array

Dùng **Min-Heap** kích thước tối đa `k`: đẩy từng số vào heap, hễ `h.Len() > k` thì `heap.Pop(&h)`. Cuối cùng `h[0]` là đáp án. Độ phức tạp: O(n log k) time, O(k) space.
