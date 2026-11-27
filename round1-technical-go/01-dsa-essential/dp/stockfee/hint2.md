# Hint 2 — LC 714 — Best Time to Buy and Sell Stock with Transaction Fee

Khởi tạo `cash = 0`, `hold = -prices[0]`. Với mỗi giá `p` tiếp theo: `cash = max(cash, hold + p - fee)` (bán có trả phí), `hold = max(hold, cash - p)` (mua). Đáp án là `cash` cuối cùng.
