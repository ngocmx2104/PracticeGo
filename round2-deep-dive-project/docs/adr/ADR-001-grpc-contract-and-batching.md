# ADR-001: Thiết kế hợp đồng gRPC nội bộ hỗ trợ Batching, FieldMask và chống Breaking Change

- **Trạng thái:** Accepted

## Bối cảnh
Dịch vụ nằm phía sau tầng API Gateway / GraphQL BFF phục vụ cả ứng dụng Web và Mobile. Các dịch vụ nội bộ giao tiếp với tần suất cao và yêu cầu hợp đồng kiểu dữ liệu chặt chẽ giữa nhiều squad (Go, Ruby, TypeScript).

## Các phương án cân nhắc
1. **REST/JSON nội bộ:** Dễ đọc bằng `curl` nhưng tốn chi phí parse JSON, không bắt buộc schema nghiêm ngặt ở bước biên dịch, hiệu năng kém hơn trên nhiều lời gọi nhỏ.
2. **gRPC Unary đơn lẻ thuần túy (`GetSession(id)`):** Kiểu mạnh, nhị phân nhanh qua HTTP/2, nhưng khi GraphQL resolver phân giải danh sách 50 công trình sẽ bắn 50 RPC con (**N+1 RPC problem**).
3. **gRPC + Protobuf (`buf`) kèm `BatchGetSessions` và `google.protobuf.FieldMask` (Được chọn).**

## Quyết định & Đánh đổi (Trade-offs)
- **Ưu điểm:**
  - Tương thích hoàn hảo với mô hình **DataLoader** của GraphQL BFF (gom 50 ID vào 1 RPC `BatchGetSessions` duy nhất -> 1 câu `SELECT ... WHERE organizer_id = ? AND id IN (...)` dưới MySQL).
  - Kiểm soát tự động bằng `buf lint` và `buf breaking` trong CI; tuân thủ nghiêm ngặt quy tắc `ENUM_UNSPECIFIED = 0` và `reserved` tag/name khi xóa trường.
- **Nhược điểm & Cách giảm thiểu:**
  - Nếu client gửi `session_ids` quá lớn (VD: 10,000 IDs) trong 1 lần `BatchGet` sẽ gây nghẽn bộ nhớ và slow query MySQL -> **Giảm thiểu:** Cưỡng chế `max_items = 100` ngay tại tầng Validation Interceptor (`CodeInvalidArgument`).
  - Cân bằng tải HTTP/2 trên K8s có thể bị dính kết nối TCP -> **Giảm thiểu:** Cấu hình `MaxConnectionAge` trên gRPC server kết hợp Envoy/ALB L7 hoặc `round_robin` headless DNS.
