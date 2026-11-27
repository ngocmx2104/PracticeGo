# Hint 2 — LC 1466 — Reorder Routes to Make All Paths Lead to the City Zero

Xây dựng danh sách kề lưu cặp `{neighbor, cost}`: cạnh gốc `u -> v` thêm `(v, cost=1)` vào `adj[u]` và `(u, cost=0)` vào `adj[v]`. DFS từ `0` (tránh quay lại `parent`) và cộng dồn `cost`.
