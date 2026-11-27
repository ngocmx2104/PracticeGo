# Hint 2 — LC 2542 — Maximum Subsequence Score

Ghép cặp `(nums1[i], nums2[i])`, sort giảm dần theo `nums2`. Duyệt từng cặp, cộng `n1` vào `sum` và đẩy vào **Min-Heap**; nếu `len(heap) > k` thì `sum -= heap.Pop()`. Khi `len(heap) == k`, cập nhật `ans = max(ans, int64(sum)*int64(n2))`.
