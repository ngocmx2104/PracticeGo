package gracefulshutdown

import (
	"context"
	"time"
)

// Hook biểu diễn một thành phần hạ tầng cần dọn dẹp khi tắt ứng dụng
// (VD: gRPC server, background event consumer, MySQL connection pool).
type Hook struct {
	Name   string
	OnStop func(ctx context.Context) error
}

// Manager quản lý danh sách các Hook khởi tạo theo thứ tự từ thấp lên cao
// (VD: Register MySQL -> Register Worker -> Register gRPC Server),
// và khi Shutdown phải đóng theo thứ tự NGƯỢC LẠI (LIFO):
//   1. Ngừng nhận request gRPC/HTTP mới & chờ in-flight RPCs xong
//   2. Ngừng nhận event mới & chờ background worker xử lý nốt
//   3. Đóng kết nối MySQL / Redis cuối cùng!
//
// (Bám sát tư duy thiết kế repo `dienvt/go-graceful-shutdown` & chuẩn K8s/ECS SIGTERM).
type Manager struct {
	hooks []Hook
}

func NewManager() *Manager {
	return &Manager{}
}

func (m *Manager) Register(name string, fn func(ctx context.Context) error) {
	m.hooks = append(m.hooks, Hook{Name: name, OnStop: fn})
}

// Shutdown chạy lần lượt từng Hook theo thứ tự LIFO (đăng ký sau tắt trước) trong tổng thời gian totalTimeout.
// Yêu cầu:
// - Tạo một context tổng với timeout = totalTimeout (nếu totalTimeout > 0).
// - Kể cả khi một Hook trả về lỗi hoặc bị kẹt cho tới lúc hết hạn context, các Hook tiếp theo
//   (như đóng DB/flush log) VẪN phải được gọi với một context phụ tối thiểu fallbackPerHookTimeout (50ms)
//   nếu context tổng đã hết hạn, hoặc truyền context tổng nếu còn thời gian — tuyệt đối không bỏ sót Hook sau!
// - Nếu một Hook hàm OnStop chạy bất đồng bộ bị treo quá hạn ctx của nó mà không tự thoát khi ctx.Done(),
//   Shutdown KHÔNG ĐƯỢC kẹt vô hạn theo goroutine đó mà phải thu thập lỗi ctx.Err() và chuyển sang Hook kế tiếp.
// - Trả về errors.Join(...) của tất cả các lỗi phát sinh (hoặc nil nếu tất cả đóng êm).
func (m *Manager) Shutdown(parent context.Context, totalTimeout time.Duration) error {
	panic("implement me")
}
