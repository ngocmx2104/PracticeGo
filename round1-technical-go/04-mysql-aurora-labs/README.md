# 04 — MySQL (Amazon Aurora) & Event-Driven Consistency Labs

Bộ bài lab này kết hợp hai mảng câu hỏi trọng yếu nhất từ **JD ANDPAD (AWS, Aurora MySQL)** và **kinh nghiệm thực chiến của anh `@dienvt`** (5 năm Fintech ZaloPay *Disbursement/Billing* + 2.8 năm *ANDPAD Video Calling Session/Participant Event-Driven Architecture*).

## Danh sách bài Lab

```bash
make one PKG=./round1-technical-go/04-mysql-aurora-labs/txrouting
make one PKG=./round1-technical-go/04-mysql-aurora-labs/sessionstate
```

| Bài Lab | Chủ đề cốt lõi | Tại sao trúng "tủ" phỏng vấn này? |
| :--- | :--- | :--- |
| `txrouting` | Clean Architecture `TxManager` qua `context.Context` + **Aurora Read/Write Splitting** chống lỗi *Replication Lag* (*Read-Your-Own-Writes*) | Trùng khớp bài viết kỹ thuật của ANDPAD Tech Blog về phân tách Writer/Reader endpoint trong suốt với `sqlx`! |
| `sessionstate` | Máy trạng thái phiên gọi/nghiệm thu (**Session State Machine**) + **Idempotency** + **Optimistic Locking** chống sự kiện đến sai thứ tự (Out-of-Order Webhooks) | Trùng khớp 100% mô tả công việc hiện tại của `@dienvt` tại ANDPAD (*maintain session call states, participant states*) và tư duy Fintech chống double-processing tại ZaloPay! |

---

## Tóm tắt kiến thức MySQL / Aurora bắt buộc nắm vững cho Round 1

1. **Tại sao trên Amazon Aurora MySQL cần cấu hình kỹ `sql.DB` Connection Pool?**
   - Khi Aurora xảy ra **Failover** (thăng cấp Reader lên làm Writer mới), DNS TTL có thể trễ vài giây và các kết nối TCP cũ trỏ vào instance Writer cũ (nay đã hạ xuống Read-Only) sẽ bắn lỗi `Error 1290: The MySQL server is running with the --read-only option`.
   - Cấu hình chuẩn: `db.SetMaxOpenConns(N)`, `db.SetMaxIdleConns(N/2)`, `db.SetConnMaxLifetime(3 * time.Minute)` (xoay vòng kết nối định kỳ ngắn hơn `wait_timeout`), `db.SetConnMaxIdleTime(1 * time.Minute)`.

2. **InnoDB `REPEATABLE READ` vs `READ COMMITTED` & Bẫy Gap Lock Deadlock:**
   - Mặc định MySQL dùng `REPEATABLE READ`. Khi chạy `SELECT ... FOR UPDATE` hoặc `UPDATE ... WHERE external_id = 'abc'` mà `'abc'` **chưa tồn tại trong index**, InnoDB khóa khoảng trống (**Gap Lock / Next-Key Lock**).
   - Hai goroutine cùng kiểm tra không thấy bản ghi -> cả hai cùng giữ shared/gap lock trên cùng một khoảng trống -> cùng gọi `INSERT` -> **Deadlock (Error 1213)** ngay lập tức!
   - *Cách xử lý chuẩn Senior:* Dùng `INSERT INTO ... ON DUPLICATE KEY UPDATE` (hoặc bắt lỗi Unique Constraint `1062`), hoặc dùng **Optimistic Locking (`UPDATE sessions SET state = ?, version = version + 1 WHERE id = ? AND version = ?`)** thay vì lạm dụng `SELECT ... FOR UPDATE`.

3. **Giải trình câu hỏi từ CV VADA: *"Tại sao bạn migrate Auth từ MySQL sang MongoDB ở VADA, còn ở ANDPAD lại dùng MySQL?"***
   - *Câu trả lời mẫu:* "Tại VADA, dữ liệu phân quyền tích hợp từ 8 sàn TMĐT có cấu trúc thuộc tính động thay đổi liên tục theo từng sàn và từng workspace, lượng đọc kiểm tra quyền theo document đơn lẻ cực lớn và không cần giao dịch nối nhiều bảng, nên document model giảm chi phí join/alter bảng. Ngược lại, với bài toán lõi B2B SaaS của ANDPAD (quản lý dự án xây dựng, tổ chức nhà thầu phụ, trạng thái phiên làm việc và đối soát chứng từ), các thực thể có quan hệ toàn vẹn tham chiếu chặt chẽ và cần giao dịch ACID nhiều bảng cùng lúc — khi đó **Aurora MySQL** kết hợp thiết kế index chuẩn và Read/Write splitting là lựa chọn đúng đắn và an toàn nhất."
