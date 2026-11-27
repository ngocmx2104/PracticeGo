# Hint 2 — LC 11 — Container With Most Water

Để có cơ hội tăng diện tích khi chiều rộng giảm, ta bắt buộc phải di chuyển vách **thấp hơn** (`if height[l] < height[r] { l++ } else { r-- }`), vì giữ lại vách thấp chỉ khiến `min(h[l], h[r])` không thể tăng.
