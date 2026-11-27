# Round 2 — Deep Dive Technical Decision (Chuẩn Bị Trước Code)

## Hội đồng ANDPAD (và anh `@dienvt`) chấm gì ở vòng này?

Round 2 **không phải** bài thi thuật toán, mà là bài kiểm tra năng lực **Senior Ownership đầu-cuối**:
1. **Ownership & Clarifying Ambiguity (25%):** Trước một bài toán mở, bạn có tự đặt câu hỏi về biên nghiệp vụ, multi-tenant isolation, SLA, luồng lỗi và chủ động chốt scope hợp lý (YAGNI) không?
2. **Technical Decisions & Trade-offs (30%):** Mọi lựa chọn (gRPC vs REST, Optimistic vs Pessimistic Lock, Transactional Outbox vs Dual-Write, Read/Write Splitting) đều phải có lý do *Tại sao chọn A thay vì B* và *Khi nào A sẽ vỡ*.
3. **Architecture & Boundaries (25%):** Tầng `domain` và `usecase` có sạch hoàn toàn khỏi `grpc`, `sql`, `redis` không? Interface có đặt ở phía **consumer** (idiomatic Go) thay vì copy kiểu Java cồng kềnh không?
4. **Coding Style & Production Hygiene (20%):** Cách đặt tên, xử lý lỗi (`%w`, `errors.Is`, Rich gRPC Interceptor), quản lý vòng đời goroutine, Graceful Shutdown, Table-driven Test + `-race`, cấu trúc package nhất quán (đặc biệt quan trọng vì anh `@dienvt` từng xây shared Go libraries chuẩn hóa code cho nhiều team tại ZaloPay).

---

## Đề xuất Bài toán Mẫu Đánh Trúng Tâm Lý Interviewer: `inspection-session-service`

Thay vì làm app Todo/Bookstore đại trà, khung thiết kế trong thư mục này mô phỏng **Dịch vụ Quản lý Phiên Nghiệm Thu Công Trường Từ Xa (`Remote Site Inspection Session Service`)**:
- Sát 100% domain ConTech của **ANDPAD** (`ANDPAD 遠隔臨場`) và kiến trúc thực tế team anh `@dienvt` đang vận hành (**GraphQL BFF -> gRPC Internal Microservice -> Aurora MySQL + Event-Driven Signaling**).
- Cho phép bạn kết nối tự nhiên với kinh nghiệm thật trong CV của mình: **Multi-tenant SaaS + Ledger/Outbox tại VADA** và **gRPC Heartbeat/Node Controller tại Viettel High Tech**.

*(Lưu ý: Nếu HR của ANDPAD gửi cho bạn một đề bài Take-home cụ thể khác, bạn chỉ cần giữ nguyên **khung xương kiến trúc, bộ 3 file ADR, chuẩn Protobuf, Interceptor, TxManager và Graceful Shutdown** này rồi thay đổi thực thể Domain theo đề bài của HR!)*

## Cấu trúc thư mục chuẩn Production để bạn tự tin triển khai code

```text
round2-deep-dive-project/
├── README.md                                     # Hướng dẫn chiến thuật trình bày Round 2
├── docs/
│   ├── 01-PRD-AND-OWNERSHIP.md                   # Tự làm rõ yêu cầu, giả định, SLA, Non-goals
│   └── adr/
│       ├── ADR-001-grpc-contract-and-batching.md # Chống N+1 từ GraphQL BFF + tiến hóa schema
│       ├── ADR-002-mysql-locking-and-outbox.md   # Optimistic Lock + Idempotency + Transactional Outbox
│       └── ADR-003-clean-arch-and-lifecycle.md   # Consumer interfaces, Error Interceptor, Graceful Shutdown
├── proto/
│   ├── buf.yaml                                  # Chuẩn lint & breaking-change detection
│   └── andpad/inspection/v1/session.proto        # Hợp đồng gRPC mẫu mực
└── schema/
    └── 001_init_mysql.sql                        # InnoDB schema: tenant-first index, version, outbox
```

## Kịch bản thuyết trình 15 phút đầu giờ ở Round 2 (Gây ấn tượng mạnh)

1. **Phút 1–3 (Business Context & Scope Ownership):** Mở `docs/01-PRD-AND-OWNERSHIP.md` — nêu rõ bài toán nghiệm thu từ xa đa nhà thầu (`Client Organizer`), các rủi ro thực tế (mạng công trường hầm ngầm chập chờn gây gửi trùng request / webhook đến sai thứ tự) và những gì bạn chủ động đưa vào In-Scope vs Out-of-Scope.
2. **Phút 4–8 (Key Architectural Decisions & Trade-offs):** Đi qua 3 bản ADR:
   - Tại sao thiết kế `BatchGetSessions` + `FieldMask` trên gRPC (giải bài toán N+1 cho GraphQL BFF phía trên).
   - Tại sao chọn MySQL Optimistic Locking (`version`) + Idempotency Key + Transactional Outbox thay vì bắn thẳng event lên SQS/Kafka (tránh dual-write mất đồng bộ trạng thái phiên).
3. **Phút 9–15 (Code Walkthrough từ trong ra ngoài):**
   - Mở `proto/.../session.proto` -> `internal/domain` (pure Go state machine + table tests) -> `internal/usecase` (giao dịch qua `TxManager` interface) -> `internal/adapter/grpc` (Interceptor gom lỗi tập trung) -> `cmd/server/main.go` (LIFO Graceful Shutdown).
