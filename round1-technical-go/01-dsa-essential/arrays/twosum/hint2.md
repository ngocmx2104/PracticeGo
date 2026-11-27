# Hint 2 — LC 1 — Two Sum

Dùng một Hash Map lưu `giá trị -> index` của các phần tử đã đi qua. Kiểm tra `target - n` có trong map trước khi thêm `n` vào map để tránh dùng lại cùng một phần tử. Độ phức tạp: O(n) time, O(n) space.
