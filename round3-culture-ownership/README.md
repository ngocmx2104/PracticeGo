# Round 3 — Culture Fit, Product Ownership & CV Defense Playbook

Tài liệu này kết nối trực tiếp kinh nghiệm thực chiến trong CV của **Mai Xuân Ngọc** (VADA Technical Lead & Viettel High Tech 4G/5G Engineer) với văn hóa **Ownership** của **ANDPAD** và góc nhìn của người phỏng vấn **`@dienvt`**.

---

## 1. Hiểu đúng Sứ mệnh & Văn hóa "Ownership" tại ANDPAD

- **Mission:** *"Bring happiness to those who build happiness"* — Ngành xây dựng tại Nhật Bản đang đối mặt với tình trạng già hóa lao động và quy trình giấy tờ/fax thủ công nặng nề. ANDPAD dùng công nghệ đám mây (bao gồm cả quản lý công trường, bản vẽ và nghiệm thu từ xa qua Video Call) để giúp kỹ sư, thợ xây làm việc nhẹ nhàng, hiệu quả hơn.
- **"Ownership" tại ANDPAD khác công ty Outsourcing ở đâu?**
  - Kỹ sư trong mỗi **Squad** không ngồi chờ nhận ticket gõ code xong là hết trách nhiệm.
  - Bạn tham gia từ bước **đặt câu hỏi ngược lại cho PM/Designer** (*"Tại sao khách hàng công trường gặp vấn đề này? Có cách đơn giản hơn mà mang lại giá trị nhanh hơn không?"*), chịu trách nhiệm thiết kế, viết test, rollout an toàn và theo dõi metrics sau khi lên production.

---

## 2. Bộ 4 Câu Chuyện Đinh Từ CV Của Bạn (Theo Khung PREP / STAR)

### Story 1: Engineer-Driven Product Ownership (Khớp 100% mô hình Squad của ANDPAD)
- **Bối cảnh (VADA):** Khách hàng doanh nghiệp lớn gặp sai lệch số liệu giữa báo cáo quảng cáo Shopee Ads và báo cáo P&L thực tế, cản trở việc ký hợp đồng.
- **Hành động của bạn:** Thay vì chỉ sửa UI hay đổ lỗi cho giới hạn API của sàn, bạn trực tiếp ngồi cùng CEO và đội Business phân tích quy tắc kế toán của sàn, chủ động thiết kế một luồng ingestion + đối soát thay thế (có rate-limit pacing, Dead-Letter Queue và cảnh báo chủ động), viết spec rõ ràng rồi dẫn dắt triển khai.
- **Kết quả:** Đối soát khớp số liệu P&L, trực tiếp giúp công ty chốt được hợp đồng khách hàng và vận hành ổn định cho quy mô tới **1M đơn hàng/tháng**.

### Story 2: Tư duy Di trú Hệ thống An toàn (Khớp với kinh nghiệm tách Microservices của `@dienvt`)
- **Bối cảnh (VADA):** Cần tái cấu trúc các dịch vụ đang chạy thật (Auth service, Master-index stateless, gộp standalone loader vào Ledger service) mà không được gây gián đoạn cho khách hàng Multi-tenant đang xem báo cáo thời gian thực.
- **Hành động của bạn:** Áp dụng **Staged, Reversible Cutovers** (triển khai từng chặng có cơ chế dual-read / shadow verify / feature flag để có thể rollback tức thì trong vài phút nếu chỉ số lỗi hoặc latency tăng).
- **Điểm nhấn kết nối với `@dienvt`:** Anh `@dienvt` từng trực tiếp rebuild hệ thống Invoice và migrate sang Microservices tại ZaloPay nên rất trân trọng kỹ sư có tư duy *rollout có đường lùi* thay vì "big-bang rewrite" liều lĩnh.

### Story 3: Xử lý Sự cố Production tốc độ cao & Tư duy Phòng ngừa Hệ thống
- **Bối cảnh (VADA):** Một sự cố production xảy ra do một luồng truy vấn nạp cùng lúc **840,000 bản ghi vào bộ nhớ RAM**, gây vọt bộ nhớ (OOM).
- **Hành động của bạn:** Không vá tạm bợ bằng cách tăng RAM vô tội vạ. Bạn khoanh vùng nhanh nguyên nhân gốc rễ, thiết kế lại luồng xử lý giới hạn bộ nhớ (**bounded-memory cursor/batch streaming**), viết integration test tái hiện tải lớn và ship bản vá lên production **ngay trong ngày**.

### Story 4: Cầu nối sang gRPC & Session State của ANDPAD
- **Bối cảnh (Viettel High Tech):** Xây dựng **gRPC/Protobuf node-health controller** bằng Go + Redis cho hạ tầng mạng lõi 4G/5G phục vụ hơn **1M+ thuê bao**, theo dõi heartbeat thời gian thực, phát hiện lỗi node và tích hợp cảnh báo bất thường 5G NWDAF.
- **Cách liên hệ cực khéo:** Nhấn mạnh rằng bài toán quản lý trạng thái kết nối, heartbeat và phát hiện rớt phiên trong viễn thông 4G/5G có bản chất kỹ thuật rất gần với bài toán quản lý `session/participant states` và `signaling` trong hệ thống thời gian thực của ANDPAD.

---

## 3. Lời Giải Cho 3 Câu Hỏi "Bẫy" Nhắm Thẳng Vào CV Của Bạn

1. **Câu hỏi bẫy 1:** *"Trong CV bạn ghi đã migrate Authorization Service từ MySQL sang MongoDB, nhưng vị trí này ở ANDPAD dùng MySQL (Aurora) làm DB chính. Vậy bạn đánh giá MySQL yếu ở đâu hay tại sao khi đó lại bỏ MySQL?"*
   - **Cách trả lời bản lĩnh:** Khẳng định quyết định phụ thuộc vào **Access Pattern & Data Shape**, không chạy theo trào lưu. Ở VADA lúc đó, chính sách quyền và metadata kết nối từ 8 nền tảng TMĐT khác nhau biến đổi cấu trúc liên tục và chỉ truy vấn theo khóa tenant/user đơn lẻ, nên MongoDB giúp giảm chi phí thay đổi schema. Còn với các hệ thống quản lý dự án xây dựng, phân quyền tổ chức nhiều tầng (`Client Organizers`), phiên nghiệm thu và chứng từ như tại ANDPAD — nơi tính toàn vẹn tham chiếu và giao dịch ACID nhiều bảng là tối thượng — **Aurora MySQL** (kết hợp JSON column cho phần thuộc tính phụ nếu cần, hoặc RBAC bảng chuẩn có covering index) là lựa chọn vượt trội và an toàn hơn hẳn.
2. **Câu hỏi bẫy 2:** *"Bạn ghi trong CV là chạy phần lớn implementation qua spec-first AI agent workflows. Vậy thực chất bạn tự viết và hiểu code đến đâu?"*
   - **Cách trả lời bản lĩnh:** Nhấn mạnh AI chỉ là công cụ tăng tốc gõ boilerplate sau khi chính bạn đã **nắm 100% đặc tả kiến trúc (Spec), thiết kế hợp đồng dữ liệu, biên giao dịch và các ca kiểm thử tự động**. Minh chứng thuyết phục nhất chính là khả năng bạn tự tay giải thích từng byte Protobuf, từng dòng race condition và trực tiếp debug sự cố 840k bản ghi trên production trong ngày.

---

## 4. Bộ Câu Hỏi Ngược Sắc Sảo Dành Cho Cuối Buổi Phỏng Vấn

### Hỏi anh `@dienvt` (Vòng Technical / Deep Dive):
1. *"Em được biết tại ANDPAD mình kết hợp tầng GraphQL cho Web/Mobile với hệ thống gRPC microservices bằng Go ở phía sau. Trong thực tế vận hành của team mình, thách thức thú vị nhất khi thiết kế ranh giới hợp đồng Protobuf hoặc xử lý độ trễ / N+1 giữa tầng GraphQL và các gRPC services nội bộ là gì ạ?"*
2. *"Với các luồng xử lý trạng thái thời gian thực theo kiến trúc Event-Driven (như trạng thái phiên làm việc hoặc tín hiệu kết nối), team mình thường ưu tiên xử lý các sự kiện đến trễ / trùng lặp ở tầng consumer như thế nào để vừa giữ code đơn giản vừa đảm bảo tính nhất quán cao?"*

### Hỏi Engineering Manager / Culture Fit (Round 3):
1. *"Ở ANDPAD Vietnam, một kỹ sư Senior trong Squad thường phối hợp với Product Manager và các đồng nghiệp bên Nhật như thế nào ngay từ giai đoạn hình thành ý tưởng tính năng (trước khi có spec chi tiết)?"*
2. *"Trong 6 tháng đầu tiên, đâu là dấu hiệu rõ nhất để anh/chị đánh giá một Senior Golang Engineer mới gia nhập thực sự thể hiện tốt tinh thần Ownership tại ANDPAD?"*
