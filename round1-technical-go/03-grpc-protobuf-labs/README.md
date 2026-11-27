# 03 — gRPC & Protobuf Deep-Dive Labs (Trọng Tâm Quyết Định)

Thư mục này được thiết kế bám sát tiêu chuẩn phỏng vấn **Senior Golang Engineer** tại **ANDPAD** (tham chiếu từ các bài viết kỹ thuật về *Proto Best Practices*, *Connect/gRPC Interceptor* và *Clean Architecture* của đội ngũ kỹ sư ANDPAD).

## Danh sách bài Lab thực hành

Chạy test cho từng bài giống hệt quy ước cũ của bạn:
```bash
make one PKG=./round1-technical-go/03-grpc-protobuf-labs/wireformat
make one PKG=./round1-technical-go/03-grpc-protobuf-labs/interceptorchain
make one PKG=./round1-technical-go/03-grpc-protobuf-labs/deadlineprop
make one PKG=./round1-technical-go/03-grpc-protobuf-labs/streamcontrol
```

| Bài Lab | Kỹ năng cốt lõi được kiểm tra | Câu hỏi phỏng vấn tương ứng |
| :--- | :--- | :--- |
| `wireformat` | Mã hóa nhị phân `Tag-Length-Value`, `Varint`, `ZigZag`, dải tag bảo lưu `19000..19999` | *"Tại sao truyền `-1` bằng `int32` tốn 10 bytes còn `sint32` chỉ tốn 1 byte? Tại sao field hay dùng nên đặt tag `1..15`?"* |
| `interceptorchain` | Thứ tự thực thi middleware onion, Panic Recovery an toàn, Multi-tenant Auth metadata, ánh xạ Domain Error -> gRPC Status | *"Làm sao giữ UseCase trong Clean Architecture không phụ thuộc `grpc/status` mà vẫn trả đúng mã lỗi chuẩn?"* |
| `deadlineprop` | Lan truyền Deadline qua chuỗi microservice, Fail-fast budget, Retry có điều kiện (`UNAVAILABLE` + Idempotent) kèm Backoff hủy tức thì theo `ctx` | *"Khi Service A gọi B gọi C bị chậm, làm sao chống hiệu ứng domino (cascading failure)?"* |
| `streamcontrol` | Luồng Server/Bidi Streaming giới hạn bộ nhớ (Bounded-memory backpressure), hủy luồng sạch không rò rỉ goroutine | *"Nếu client ngắt kết nối giữa chừng khi đang stream 800,000 bản ghi từ DB, chuyện gì xảy ra phía server?"* |
| `proto-review-challenge` | Tìm và sửa 10 lỗi thiết kế `.proto` kinh điển chống Breaking Change | *"Khi review PR sửa file `.proto` của đồng đội, bạn kiểm tra những tiêu chí nào?"* |

---

## Tóm tắt lý thuyết "Hỏi Xoáy Đáp Xoay" Senior gRPC cần thuộc nằm lòng

### 1. HTTP/2 Multiplexing & Bài toán Load Balancing trên Kubernetes / AWS
- **Cơ chế:** gRPC dùng HTTP/2 gửi nhiều luồng (streams) bất đồng bộ trên **một kết nối TCP duy nhất** (persistent connection).
- **Vấn đề thực tế:** Kubernetes `ClusterIP` Service (kube-proxy iptables/IPVS) hoặc AWS NLB mặc định cân bằng tải ở **Layer 4 (TCP connection)**. Một khi kết nối TCP đã thiết lập từ Pod A sang Pod B1, mọi RPC tiếp theo đều dồn vào Pod B1; các Pod B2, B3 mới scale-out sẽ ngồi chơi!
- **Giải pháp & Trade-offs:**
  1. **L7 Proxy / Load Balancer (Envoy, Istio/Linkerd, hoặc AWS ALB với target group `HTTP2`/`gRPC`):** Hiểu khung HTTP/2 `HEADERS`/`DATA`, chia đều từng RPC call sang các pod đích. *Đánh đổi:* Thêm 1 network hop (~0.5–2ms latency) và tốn CPU proxy.
  2. **Client-side Load Balancing + Headless Service (`clusterIP: None`):** Client Go dùng `dns:///service-name:50051` kèm service config `{"loadBalancingConfig": [{"round_robin":{}}]}` để tự lấy danh sách IP các pod và chia tải trực tiếp. *Đánh đổi:* Độ trễ thấp nhất (zero extra hop), nhưng DNS caching hoặc cập nhật endpoint khi pod chết có thể trễ vài giây nếu không cấu hình `MaxConnectionAge` ở server `keepalive`.
  3. **Mẹo Production cực hay:** Cấu hình `keepalive.ServerParameters{MaxConnectionAge: 5 * time.Minute, MaxConnectionAgeGrace: 30 * time.Second}` trên gRPC Server để định kỳ buộc client mở kết nối mới, giúp phân bổ lại tải tự nhiên khi autoscale!

### 2. Head-of-Line (HoL) Blocking: HTTP/1.1 vs HTTP/2 vs HTTP/3 (QUIC)
- HTTP/2 giải quyết **Application-layer HoL blocking** của HTTP/1.1 nhờ multiplexing các frame trên nhiều stream ID.
- Tuy nhiên, HTTP/2 **vẫn bị TCP-layer HoL blocking**: Nếu mất 1 gói tin TCP trên đường truyền mạng chập chờn, hệ điều hành giữ lại toàn bộ các gói tin sau để chờ retransmit theo đúng thứ tự byte TCP -> làm nghẽn tất cả các gRPC stream đang đi chung kết nối TCP đó. (Trong trường hợp tải cực lớn trên mạng có packet loss, gRPC client pool mở nhiều kết nối TCP hoặc HTTP/3 QUIC sẽ khắc phục điểm này).

### 3. Quy tắc tương thích ngược/xuôi (Backward & Forward Compatibility) trong Protobuf
1. **Tuyệt đối không đổi tag number** của trường đang tồn tại.
2. **Khi xóa trường hoặc giá trị enum:** Bắt buộc thêm cả `reserved <tag>;` lẫn `reserved "<field_name>";` (phòng ngừa phá hỏng cả binary wire format lẫn ProtoJSON serialization!).
3. **Chuyển đổi kiểu tương thích trên wire:** `int32`, `uint32`, `int64`, `uint64`, `bool` dùng chung wire type `0` (Varint) nên đọc chéo được (nhưng cẩn thận tràn số); `sint32`/`sint64` dùng ZigZag nên **không tương thích** với `int32`/`int64`.
4. **Presence trong Proto3:** Mặc định scalar field (`int64 count = 1`) không phân biệt được client gửi `0` hay không gửi gì (trên wire đều không ghi byte nào để tiết kiệm băng thông). Khi cần phân biệt rõ (ví dụ API cập nhật giá trị về `0` hoặc `""`), dùng từ khóa `optional` (Proto3.15+) hoặc `google.protobuf.FieldMask`.
