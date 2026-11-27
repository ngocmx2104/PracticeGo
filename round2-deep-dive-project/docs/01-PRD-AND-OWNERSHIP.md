# Product Specification & Engineering Ownership: Remote Inspection Session Service

## 1. Bối cảnh nghiệp vụ (Problem Statement)
Trong quá trình thi công xây dựng, kỹ sư giám sát chính (ở văn phòng Tokyo/Osaka) cần thực hiện các phiên **nghiệm thu từ xa qua video** với đội trưởng thi công tại công trường. Dịch vụ `inspection-session-service` đóng vai trò **Internal Core Microservice** quản lý vòng đời phiên nghiệm thu, người tham gia và phát sự kiện đồng bộ trạng thái sang các dịch vụ lân cận (Notification, Recording, Billing).

## 2. Chủ động làm rõ điểm mờ & Chốt giả định (Assumptions)
| Điểm mờ thường gặp | Quyết định chốt của Engineer (Ownership) | Lý do thực tế |
| :--- | :--- | :--- |
| Dữ liệu giữa các công ty xây dựng (`Organizer`) cách ly thế nào? | **Logical Multi-tenancy ở cấp độ query & index** (`organizer_id` bắt buộc đứng đầu mọi khóa truy vấn & trích xuất từ gRPC Auth Metadata, không tin dữ liệu body từ client). | Cân bằng chi phí vận hành trên một cụm Aurora MySQL chung mà vẫn chặn tuyệt đối lỗi IDOR chéo tenant. |
| Mạng 4G tại tầng hầm công trường chập chờn khiến mobile app bấm "Bắt đầu / Chốt nghiệm thu" nhiều lần? | Bắt buộc truyền **`idempotency_key`** cho mọi RPC làm thay đổi trạng thái quan trọng (`CreateSession`, `TransitionSessionState`). | Tránh tạo trùng phiên hoặc phát 2 sự kiện thanh toán/thông báo giống hệt nhau. |
| Tầng BFF (GraphQL/REST) bên trên hiển thị danh sách 50 hạng mục kèm trạng thái phiên gọi tương ứng? | Cung cấp **`BatchGetSessions`** (tối đa 100 IDs/lần) kèm `FieldMask` + phân trang theo **Cursor (`scheduled_at, id`)** thay vì `OFFSET`. | Ngăn chặn triệt để bão **N+1 gRPC calls** từ GraphQL DataLoader và giữ độ trễ ổn định khi bảng lên hàng chục triệu dòng. |
| Webhook từ đối tác Video Call thứ ba báo `ENDED` đến trước `LIVE`? | Lưu cột `last_event_seq` / kiểm tra đồ thị chuyển trạng thái hợp lệ (**State Machine**) kết hợp **Optimistic Locking (`version`)**. | Bảo vệ tính đúng đắn của trạng thái phiên trước sự kiện bất đồng bộ đến sai thứ tự. |

## 3. Mục tiêu phi chức năng (SLOs / NFRs)
- **Độ trễ (Latency):** Unary đọc p99 < 25ms, ghi chuyển trạng thái p99 < 60ms.
- **Độ tin cậy (Reliability):** Không làm rơi bất kỳ sự kiện chuyển trạng thái nào khi publish ra message broker nhờ **Transactional Outbox**; không đứt ngang giao dịch đang xử lý khi K8s/ECS rolling deploy nhờ **Graceful Shutdown**.
- **Out-of-Scope trong phạm vi bản mẫu (YAGNI):** Không tự xây WebRTC media server (tích hợp qua adapter interface với 3rd-party provider); phần worker đẩy Outbox lên AWS SNS/SQS cài đặt bằng polling batch gọn nhẹ, dễ nâng cấp sang Debezium CDC nếu lưu lượng vượt >5,000 writes/sec.
