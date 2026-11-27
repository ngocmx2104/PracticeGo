# PracticeGo — Senior Golang Backend Interview Preparation

Kho luyện tập thực chiến bằng **Go 1.25+** được tổ chức theo cấu trúc **3 vòng phỏng vấn Senior Backend Engineer**, kết hợp giữa nền tảng thuật toán (**LeetCode 75**), **Go Concurrency & Graceful Shutdown**, **gRPC / Protocol Buffers**, **MySQL (Amazon Aurora) Consistency**, và **System Design / ADR**.

> Mỗi bài toán là một Go package độc lập với bộ **table-driven unit tests** viết sẵn và hàm chờ `panic("implement me")`. Hoàn thành bài = pass toàn bộ test (kèm `-race` cho các bài concurrency).

---

## Cấu Trúc Repository

```text
PracticeGo/
├── Makefile                                      # Lệnh chạy nhanh: test, one, bench, lint, new
├── go.mod                                        # Go 1.25 module (zero external dependencies cho core labs)
├── README.md                                     # Tài liệu tổng quan & hướng dẫn sử dụng
├── ANDPAD_STUDY_GUIDE.md                         # Lộ trình ôn tập chi tiết theo từng chặng
│
├── round1-technical-go/                          # VÒNG 1: Technical Golang, DSA, gRPC & MySQL
│   ├── 01-dsa-essential/                         # 75/75 bài LeetCode 75 (22 patterns) + 11 bài Bonus
│   │   ├── README.md                             # Bảng phân tầng độ ưu tiên P0 -> P1 -> P2
│   │   └── <topic>/<problem>/                    # solution.go, solution_test.go, hint1.md, hint2.md, hint3.md
│   ├── 02-concurrency-lifecycle/                 # Concurrency & Production Lifecycle
│   │   ├── workerpool/                           # Worker pool giữ thứ tự kết quả & context cancellation
│   │   ├── fanin/                                # Merge N channels không leak goroutine
│   │   └── gracefulshutdown/                     # LIFO Shutdown Manager không treo stream
│   ├── 03-grpc-protobuf-labs/                    # Chuyên đề trọng tâm: gRPC & Protobuf
│   │   ├── README.md                             # Lý thuyết Wire Format, Schema Evolution & AWS/K8s LB
│   │   ├── wireformat/                           # Varint, ZigZag (sint32/64), Tag encoding & Reserved range
│   │   ├── interceptorchain/                     # Recovery -> Tenant Auth Metadata -> Error Mapping
│   │   ├── deadlineprop/                         # Deadline Budget Propagation & Idempotent Backoff Retry
│   │   ├── streamcontrol/                        # Bounded-Memory Streaming Backpressure
│   │   └── proto-review-challenge/               # Bài tập review bắt 10 lỗi thiết kế .proto
│   └── 04-mysql-aurora-labs/                     # MySQL / Amazon Aurora & Event-Driven Consistency
│       ├── README.md                             # Connection Pool, InnoDB Gap Lock & Read/Write Splitting
│       ├── txrouting/                            # Context-aware TxManager & Aurora Writer/Reader routing
│       └── sessionstate/                         # Event-driven State Machine + Idempotency + Optimistic Lock
│
├── round2-deep-dive-project/                     # VÒNG 2: Deep Dive Technical Decision & Architecture
│   ├── README.md                                 # Hướng dẫn thuyết trình & tiêu chí đánh giá Ownership
│   ├── docs/
│   │   ├── 01-PRD-AND-OWNERSHIP.md               # Làm rõ yêu cầu mơ hồ, giả định & SLOs
│   │   └── adr/                                  # Architecture Decision Records (ADR-001..003)
│   ├── proto/                                    # buf.yaml & hợp đồng gRPC (BatchGet + FieldMask)
│   └── schema/                                   # Aurora MySQL InnoDB schema (Tenant-first index + Outbox)
│
├── round3-culture-ownership/                     # VÒNG 3: Culture Fit, Ownership & Behavioral
│   └── README.md                                 # Kịch bản STAR/PREP, System Trade-offs & Reverse Questions
│
└── templates/                                    # Template sinh bài tập mới với `make new`
```

---

## Bắt Đầu Nhanh (Quick Start)

### Yêu cầu môi trường
- **Go 1.25+**
- `staticcheck` (tùy chọn, dùng cho `make lint`)

### Các lệnh `Makefile` thường dùng

```bash
# Chạy test cho 1 bài cụ thể (khuyên dùng khi đang luyện)
make one PKG=./round1-technical-go/03-grpc-protobuf-labs/interceptorchain

# Chạy kèm Race Detector (BẮT BUỘC với concurrency, gRPC & state machine)
go test -race -v ./round1-technical-go/02-concurrency-lifecycle/...

# Chạy benchmark & kiểm tra memory allocations
make bench PKG=./round1-technical-go/01-dsa-essential/arrays/twosum

# Chạy toàn bộ test suite
make test

# Kiểm tra static analysis & vet
go vet ./...
make lint

# Tạo khung bài tập mới từ templates/
make new NAME=round1-technical-go/01-dsa-essential/graph/courseschedule
```

---

## Nội Dung Chi Tiết Từng Phần

### 1. DSA Essential — LeetCode 75 + Hệ Thống Hint 3 Cấp Độ (`01-dsa-essential`)
Bao phủ trọn vẹn **75/75 bài LeetCode 75** chia theo **22 nhóm pattern** cùng **11 bài kinh điển** (`twosum` đã giải mẫu, `lru`, `longestsubstr`, `islands`, `topk`...), được phân hạng ưu tiên **P0 $\to$ P1 $\to$ P2** tại [01-dsa-essential/README.md](./round1-technical-go/01-dsa-essential/README.md).

Mỗi thư mục bài tập đi kèm **3 file gợi ý tách biệt** để chống spoil khi đang suy nghĩ:
- `hint1.md` — Định hướng tư duy (Intuition), không lộ thuật toán.
- `hint2.md` — Hướng tiếp cận thuật toán, edge cases và độ phức tạp mục tiêu.
- `hint3.md` — Các hàm/package chuẩn trong Go (`container/heap`, `slices`, `strings.Builder`, `sort.Search`...).

### 2. Go Concurrency & Production Lifecycle (`02-concurrency-lifecycle`)
| Package | Trọng tâm kỹ thuật |
| :--- | :--- |
| `workerpool` | Giới hạn `n` worker, giữ nguyên thứ tự kết quả, ưu tiên `ctx.Err()`, không leak goroutine |
| `fanin` | Hợp nhất nhiều channel đầu vào, đóng `out` an toàn khi tất cả hoàn tất hoặc `ctx` bị hủy |
| `gracefulshutdown` | Đóng tài nguyên theo thứ tự **LIFO** (gRPC server $\to$ Worker $\to$ DB pool) có timeout bảo vệ |

### 3. gRPC & Protocol Buffers Labs (`03-grpc-protobuf-labs`)
Chi tiết lý thuyết và bài tập xem tại [03-grpc-protobuf-labs/README.md](./round1-technical-go/03-grpc-protobuf-labs/README.md):
- **`wireformat`:** Tự cài đặt `EncodeVarint`/`DecodeVarint`, `ZigZag` (`sint32`/`sint64`), `EncodeTag` và kiểm tra dải reserved `19000..19999`.
- **`interceptorchain`:** Xây dựng middleware chain `Recovery` $\to$ `Auth/Tenant Metadata` $\to$ `Domain-to-gRPC Status Mapping` không làm rò rỉ chi tiết DB.
- **`deadlineprop`:** Tính toán và cắt giảm `context.WithDeadline` khi gọi downstream + Exponential Backoff Retry an toàn chỉ cho `Idempotent` RPC.
- **`streamcontrol`:** Pipeline truyền tải streaming giới hạn RAM (`maxInFlight`), đồng bộ hóa `dst.Send` tránh data race.
- **`proto-review-challenge`:** Thử thách đọc và phát hiện 10 lỗi breaking-change / anti-pattern trong file `.proto`.

### 4. MySQL (Amazon Aurora) & State Consistency (`04-mysql-aurora-labs`)
Chi tiết xem tại [04-mysql-aurora-labs/README.md](./round1-technical-go/04-mysql-aurora-labs/README.md):
- **`txrouting`:** Quản lý Transaction qua `context.Context` (tái sử dụng nested tx, rollback khi panic) + Read/Write Splitting chống Aurora Replica Lag (*Read-Your-Own-Writes*).
- **`sessionstate`:** Máy trạng thái đa tenant chống sự kiện đến trùng lặp (**Idempotency**) và sai thứ tự (**Out-of-Order sequence**) kết hợp **Optimistic Locking**.

### 5. Deep Dive Project & Culture Fit (`round2-deep-dive-project` & `round3-culture-ownership`)
- **Round 2 ([round2-deep-dive-project/README.md](./round2-deep-dive-project/README.md)):** Bộ khung thiết kế `inspection-session-service` gồm PRD, 3 bản ADR (Batch gRPC cho GraphQL BFF, Optimistic Locking + Transactional Outbox, Clean Architecture + LIFO Shutdown), hợp đồng `session.proto` và schema MySQL.
- **Round 3 ([round3-culture-ownership/README.md](./round3-culture-ownership/README.md)):** Khung trả lời tình huống Ownership (STAR/PREP) và bộ câu hỏi thảo luận kỹ thuật.

---

## Quy Ước Luyện Tập

1. Mở `solution_test.go` đọc kỹ đề bài và toàn bộ edge cases trước.
2. Tự bấm giờ **25 phút**, xác định rõ độ phức tạp Time/Space trước khi gõ dòng code đầu tiên.
3. Viết lời giải trong `solution.go` (không sửa test). Nếu bí quá 15 phút mới mở lần lượt `hint1.md` $\to$ `hint2.md` $\to$ `hint3.md`.
4. Đối chiếu style chuẩn idiomatic Go với bài mẫu `round1-technical-go/01-dsa-essential/arrays/twosum/solution.go` (early return, pre-allocate slice/map, table-driven tests).
