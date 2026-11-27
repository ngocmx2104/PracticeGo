# Lộ Trình Luyện Tập Thực Chiến Tại `PracticeGo` — Vị Trí Senior Golang Engineer (ANDPAD)

Toàn bộ kho bài tập đã được phân chia rõ theo **3 Vòng Phỏng Vấn** và cá nhân hóa sát với:
1. Hồ sơ của **Mai Xuân Ngọc** (Technical Lead @ VADA & 4G/5G Go/gRPC Engineer @ Viettel High Tech).
2. Hồ sơ của người phỏng vấn **`@dienvt`** (5+ năm ZaloPay Go/gRPC/Fintech -> Senior SE tại ANDPAD phụ trách **Video Calling Service: GraphQL + Internal gRPC + Event-Driven Session/Participant States + Multi-tenant Client Organizers**).

*(Lưu ý: Toàn bộ code và `README.md` / `Makefile` gốc của bạn được giữ nguyên 100%, không sửa đổi).*

---

## Cách chạy nhanh từng bài Lab

### Round 1 — Trọng tâm số 1: gRPC & Protobuf (`03-grpc-protobuf-labs`)
```bash
# 1. Wire Format: Varint, ZigZag (sint32/sint64), Tag encoding & Reserved range (19000..19999)
make one PKG=./round1-technical-go/03-grpc-protobuf-labs/wireformat

# 2. Chuỗi Unary Interceptor: Panic Recovery -> Tenant Auth Metadata -> Domain Error Mapping
make one PKG=./round1-technical-go/03-grpc-protobuf-labs/interceptorchain

# 3. Deadline Budget Propagation & Idempotent Exponential Backoff Retry
make one PKG=./round1-technical-go/03-grpc-protobuf-labs/deadlineprop

# 4. Bounded-Memory Streaming Dispatcher & Backpressure (liên hệ case 840k OOM trong CV)
make one PKG=./round1-technical-go/03-grpc-protobuf-labs/streamcontrol
```
- Đọc thêm bài tập bắt lỗi `.proto` thực chiến tại: `round1-technical-go/03-grpc-protobuf-labs/proto-review-challenge/broken_order_v1.proto`.

### Round 1 — Trọng tâm số 2: Go Concurrency & Graceful Shutdown (`02-concurrency-lifecycle`)
```bash
make one PKG=./round1-technical-go/02-concurrency-lifecycle/gracefulshutdown
make one PKG=./round1-technical-go/02-concurrency-lifecycle/workerpool
make one PKG=./round1-technical-go/02-concurrency-lifecycle/fanin
```
*(Luôn chạy thêm `go test -race ./...` trên các gói này sau khi code xong!)*

### Round 1 — Trọng tâm số 3: Aurora MySQL & Event-Driven State Machine (`04-mysql-aurora-labs`)
```bash
# Clean Architecture Transaction qua context + Aurora Read/Write Splitting (chống Replica Lag)
make one PKG=./round1-technical-go/04-mysql-aurora-labs/txrouting

# Máy trạng thái phiên Video Call + Idempotency + Chống Out-of-Order Webhooks (đúng bài toán @dienvt!)
make one PKG=./round1-technical-go/04-mysql-aurora-labs/sessionstate
```

### Round 1 — Khởi động phản xạ DSA theo chuẩn LeetCode 75 (`01-dsa-essential`)
Trọn bộ **75/75 bài LeetCode 75** chia theo 22 chủ đề (cùng 11 bài bonus thực chiến như `design/lru`, `arrays/twosum`) đã sẵn sàng kèm bảng xếp hạng độ ưu tiên **P0 -> P1 -> P2** tại:
- `round1-technical-go/01-dsa-essential/README.md`

Ưu tiên giải nhóm **24 bài P0** + `design/lru` trước (VD: `binarysearch/kokobananas`, `monotonicstack/dailytemps`, `intervals/eraseoverlap`, `stack/decodestring`, `queue/recentcalls`, `tree/lca`, `graph/rottingoranges`, `trie/implementtrie`):
```bash
make one PKG=./round1-technical-go/01-dsa-essential/binarysearch/kokobananas
```

---

## Round 2 — Deep Dive Technical Decision (`round2-deep-dive-project`)
Xem chi tiết chiến lược thuyết trình, PRD, bộ 3 file ADR, hợp đồng `session.proto` (có `BatchGetSessions` chống N+1 từ GraphQL BFF) và MySQL Schema tại:
- `round2-deep-dive-project/README.md`

---

## Round 3 — Culture Fit, Ownership & CV Defense (`round3-culture-ownership`)
Xem bộ 4 câu chuyện STAR/PREP từ CV, cách hóa giải câu hỏi bẫy *"MySQL sang MongoDB"* và danh sách câu hỏi ngược dành riêng cho `@dienvt` tại:
- `round3-culture-ownership/README.md`
