# Hint 1 — LC 437 — Path Sum III

Hãy nhớ lại bài toán tìm số mảng con có tổng bằng `K` bằng **Prefix Sum + Hash Map**: trên một đường từ `root` xuống node hiện tại, nếu `currSum - targetSum` đã từng xuất hiện `freq` lần ở tổ tiên phía trên, thì có đúng `freq` đường đi kết thúc tại node hiện tại đạt tổng `targetSum`!
