# ADR-002: Kiểm soát đồng thời trên MySQL bằng Optimistic Locking, Idempotency Key và Transactional Outbox

- **Trạng thái:** Accepted

## Bối cảnh
Nhiều tác nhân có thể cập nhật cùng một phiên nghiệm thu đồng thời (giám sát viên bấm kết thúc trên Web, đội trưởng bấm trên Mobile, và webhook từ 3rd-party Video Provider gọi về). Đồng thời, mỗi lần chuyển trạng thái thành công bắt buộc phải phát sự kiện `SessionStateChanged` sang hệ thống Event-Driven mà không được phép lệch dữ liệu giữa MySQL và Message Broker (AWS SNS/SQS).

## Quyết định
1. **Optimistic Locking (`version`) thay vì Pessimistic Locking (`SELECT ... FOR UPDATE`) cho thao tác chuyển trạng thái:**
   - Câu lệnh cập nhật: `UPDATE inspection_sessions SET state = ?, version = version + 1, updated_at = ? WHERE organizer_id = ? AND id = ? AND version = ?`.
   - Nếu `RowsAffected == 0`, trả lỗi miền `ErrVersionConflict` -> Interceptor ánh xạ thành gRPC `codes.Aborted` để client biết có xung đột và đọc lại trạng thái mới.
   - *Lý do:* Giữ thời gian khóa dòng trong InnoDB ngắn nhất, tránh **Gap Lock Deadlock** ở mức cô lập mặc định `REPEATABLE READ` của Aurora MySQL.
2. **Bảng `idempotency_keys` gắn theo `(organizer_id, idempotency_key)`:**
   - Chặn thực thi kép khi mobile retry do rớt mạng công trường.
3. **Transactional Outbox Pattern:**
   - Ghi bản ghi trạng thái mới, khóa idempotency và sự kiện vào bảng `outbox_events` **trong cùng một giao dịch ACID trên Aurora Writer** thông qua `TxManager.RunInTx(ctx, ...)`.
   - Background Relay Worker đọc lô nhỏ (`FOR UPDATE SKIP LOCKED`) đẩy lên AWS SQS/SNS và đánh dấu `published_at`.

## Đánh đổi (Trade-offs)
- Tốn thêm 1 lần `INSERT` vào bảng `outbox_events` trong mỗi giao dịch ghi và cần job dọn dẹp (`DELETE`/`PARTITION DROP`) các sự kiện đã gửi sau 7 ngày, đổi lại loại bỏ hoàn toàn lỗi kinh điển **Dual-Write** (cập nhật DB xong nhưng crash trước khi gửi queue, hoặc gửi queue xong nhưng rollback DB).
