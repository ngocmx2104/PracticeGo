# Hint 2 — LC 2336 — Smallest Number in Infinite Set

`AddBack(num)`: chỉ thêm nếu `num < cur` VÀ `num` chưa nằm trong Heap (dùng thêm `inHeap map[int]bool` để chống trùng lặp). `PopSmallest()`: nếu Heap khác rỗng thì Pop từ Heap (và xóa khỏi `inHeap`), ngược lại lấy `cur` rồi `cur++`.
