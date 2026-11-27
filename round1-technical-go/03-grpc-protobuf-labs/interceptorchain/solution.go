package interceptorchain

import (
	"context"
	"errors"
	"fmt"
)

// Code mô phỏng chuẩn google.golang.org/grpc/codes.Code để luyện tập không phụ thuộc thư viện ngoài.
type Code uint32

const (
	CodeOK              Code = 0
	CodeInvalidArgument Code = 3
	CodeNotFound        Code = 5
	CodeAborted         Code = 10
	CodeInternal        Code = 13
	CodeUnauthenticated Code = 16
)

// StatusError đại diện lỗi tầng giao thức gRPC (tương đương status.Status).
type StatusError struct {
	Code    Code
	Message string
}

func (e *StatusError) Error() string {
	return fmt.Sprintf("rpc error: code = %d desc = %s", e.Code, e.Message)
}

// Domain errors thuộc tầng UseCase/Domain — hoàn toàn KHÔNG biết về gRPC Code.
var (
	ErrDomainNotFound   = errors.New("entity not found")
	ErrDomainValidation = errors.New("invalid business input")
	ErrDomainConflict   = errors.New("optimistic lock conflict")
)

type UnaryHandler func(ctx context.Context, req any) (any, error)
type UnaryServerInterceptor func(ctx context.Context, req any, fullMethod string, handler UnaryHandler) (any, error)

type incomingMDKey struct{}
type tenantCtxKey struct{}

// WithIncomingMetadata giả lập metadata.NewIncomingContext trong gRPC.
func WithIncomingMetadata(ctx context.Context, md map[string]string) context.Context {
	return context.WithValue(ctx, incomingMDKey{}, md)
}

func IncomingMetadata(ctx context.Context) map[string]string {
	md, _ := ctx.Value(incomingMDKey{}).(map[string]string)
	return md
}

// TenantIDFromContext lấy tenant_id đã được xác thực ở tầng Interceptor.
func TenantIDFromContext(ctx context.Context) (string, bool) {
	v, ok := ctx.Value(tenantCtxKey{}).(string)
	return v, ok && v != ""
}

func withTenantID(ctx context.Context, tenantID string) context.Context {
	return context.WithValue(ctx, tenantCtxKey{}, tenantID)
}

// ChainUnaryInterceptors nối danh sách interceptors theo mô hình củ hành (onion):
// interceptors[0] chạy đầu tiên trước khi vào interceptors[1] ... -> handler cuối cùng.
func ChainUnaryInterceptors(interceptors ...UnaryServerInterceptor) UnaryServerInterceptor {
	panic("implement me")
}

// RecoveryInterceptor bắt mọi panic xảy ra bên trong handler/interceptors phía sau,
// gọi onPanic(recovered) nếu onPanic != nil để ghi log nội bộ,
// và trả về *StatusError{Code: CodeInternal, Message: "internal server error"}
// (TUYỆT ĐỐI không nối chuỗi nội dung panic nhạy cảm vào Message trả cho client!).
func RecoveryInterceptor(onPanic func(p any)) UnaryServerInterceptor {
	panic("implement me")
}

// TenantAuthInterceptor đọc header "x-tenant-id" từ IncomingMetadata(ctx).
// - Nếu fullMethod nằm trong publicMethods (map[string]bool) -> bỏ qua kiểm tra, gọi tiếp handler.
// - Nếu thiếu hoặc rỗng (sau khi bỏ khoảng trắng) -> trả *StatusError{Code: CodeUnauthenticated, Message: "missing tenant_id"}.
// - Nếu hợp lệ -> gắn vào ctx qua withTenantID rồi gọi handler.
func TenantAuthInterceptor(publicMethods map[string]bool) UnaryServerInterceptor {
	panic("implement me")
}

// ErrorMappingInterceptor chuyển đổi lỗi từ tầng UseCase sang *StatusError chuẩn gRPC:
// - err == nil -> trả nguyên resp, nil
// - Đã là *StatusError (dùng errors.As) -> giữ nguyên không bọc đè
// - errors.Is(err, ErrDomainValidation) -> CodeInvalidArgument, err.Error()
// - errors.Is(err, ErrDomainNotFound)   -> CodeNotFound, err.Error()
// - errors.Is(err, ErrDomainConflict)   -> CodeAborted, err.Error()
// - Các lỗi không xác định khác (VD: lỗi SQL driver nhạy cảm) -> CodeInternal, "internal server error"
func ErrorMappingInterceptor() UnaryServerInterceptor {
	panic("implement me")
}
