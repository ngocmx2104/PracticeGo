# Hint 1 — LC 1466 — Reorder Routes to Make All Paths Lead to the City Zero

Bỏ qua chiều mũi tên thì đồ thị này là một **cây** (không có chu trình). Nếu ta đi DFS từ gốc `0` tỏa ra ngoài, bất kỳ cạnh nào đi từ `cha -> con` (cùng chiều duyệt ra ngoài) thì đều phải đảo chiều lại thành `con -> cha`!
