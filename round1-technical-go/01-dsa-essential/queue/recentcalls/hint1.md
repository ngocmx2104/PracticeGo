# Hint 1 — LC 933 — Number of Recent Calls

Vì các timestamp `t` tăng nghiêm ngặt, mọi request cũ hơn `t - 3000` ở đầu hàng đợi sẽ không bao giờ còn hợp lệ cho các lần `Ping` sau nữa — có thể vứt bỏ vĩnh viễn.
