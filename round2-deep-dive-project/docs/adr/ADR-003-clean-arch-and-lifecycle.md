# ADR-003: Pragmatic Clean Architecture, Tập trung hóa Error Interceptor & LIFO Graceful Shutdown

- **Trạng thái:** Accepted

## Quyết định kiến trúc mã nguồn
1. **3 tầng tinh gọn đúng chất Go (không over-engineering):**
   - `internal/domain`: Thực thể `Session`, quy tắc chuyển trạng thái (`CanTransitionTo`), và các biến lỗi thuần Go (`ErrSessionNotFound`, `ErrInvalidStateTransition`, `ErrVersionConflict`). **Zero external dependencies.**
   - `internal/usecase`: Điều phối luồng nghiệp vụ; định nghĩa các `Repository` và `TxManager` interface ngay tại nơi sử dụng (*"Accept interfaces, return structs"*).
   - `internal/adapter`: Triển khai chi tiết `grpc` (handlers + interceptors) và `mysql` (`sqlx`/standard `database/sql` + Aurora Writer/Reader routing).
2. **Tập trung hóa chuyển đổi lỗi tại gRPC Interceptor:**
   - Handler không lặp lại khối `if errors.Is(...)` nhàm chán. `ErrorMappingInterceptor` chịu trách nhiệm duy nhất chuyển đổi lỗi miền sang `codes.Code` + `errdetails`, đồng thời che giấu mọi lỗi hạ tầng nhạy cảm (`sql.ErrConnDone`, cú pháp SQL) dưới `codes.Internal` và ghi log cấu trúc `slog` kèm `trace_id`, `organizer_id`.
3. **LIFO Graceful Shutdown khi nhận `SIGTERM`:**
   - Bước 1: Đổi `grpc_health_v1` sang `NOT_SERVING` để ALB/K8s ngắt kết nối mới.
   - Bước 2: Gọi `grpcServer.GracefulStop()` có `timeout` bảo vệ (fallback `Stop()`).
   - Bước 3: Dừng `OutboxRelayWorker` chờ gửi nốt batch hiện tại.
   - Bước 4: Đóng Aurora MySQL Writer/Reader pools cuối cùng.
