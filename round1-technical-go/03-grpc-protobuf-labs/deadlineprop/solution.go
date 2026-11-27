package deadlineprop

import (
	"context"
	"errors"
	"time"
)

type Code uint32

const (
	CodeOK               Code = 0
	CodeInvalidArgument  Code = 3
	CodeDeadlineExceeded Code = 4
	CodeUnavailable      Code = 14
)

type RPCError struct {
	Code Code
	Msg  string
}

func (e *RPCError) Error() string { return e.Msg }

type CallPolicy struct {
	MinRemainingBudget time.Duration // Nếu ctx còn lại ít hơn ngưỡng này -> fail-fast không gọi downstream
	PerAttemptTimeout  time.Duration // Timeout tối đa cho mỗi lần thử đơn lẻ (nếu > 0)
	MaxAttempts        int           // Tổng số lần gọi tối đa (>= 1)
	InitialBackoff     time.Duration // Thời gian chờ sau lần lỗi đầu tiên (nhân đôi sau mỗi lần retry)
	IsIdempotent       bool          // Chỉ được retry khi IsIdempotent == true!
}

// InvokeWithPolicy thực thi lời gọi downstream RPC tuân thủ chuẩn Google SRE / gRPC Retry:
// 1. Trước mỗi attempt: nếu ctx đã bị hủy/hết hạn -> trả lỗi ngay.
//    Nếu ctx có Deadline và thời gian còn lại < policy.MinRemainingBudget ->
//    trả &RPCError{Code: CodeDeadlineExceeded, Msg: "insufficient deadline budget"} ngay lập tức (không gọi fn).
// 2. Tạo child context cho mỗi attempt: nếu policy.PerAttemptTimeout > 0, áp context.WithTimeout(ctx, PerAttemptTimeout)
//    và luôn cancel() ngay sau khi attempt kết thúc (không dùng defer trong vòng lặp gây giữ tài nguyên!).
// 3. Nếu fn thành công -> trả kết quả ngay.
// 4. Chỉ retry khi đồng thời thỏa:
//    - attempt < policy.MaxAttempts
//    - policy.IsIdempotent == true
//    - lỗi trả về từ fn là *RPCError có Code == CodeUnavailable
// 5. Khi chờ backoff (InitialBackoff * 2^(attempt-1)): phải lắng nghe ctx.Done() bằng time.NewTimer
//    (không dùng time.Sleep làm kẹt khi caller cancel, và nhớ Stop() timer tránh rò rỉ).
func InvokeWithPolicy[T any](ctx context.Context, policy CallPolicy, fn func(context.Context) (T, error)) (T, error) {
	panic("implement me")
}

// IsDeadlineExceeded hỗ trợ kiểm tra cả context.DeadlineExceeded lẫn RPCError{CodeDeadlineExceeded}.
func IsDeadlineExceeded(err error) bool {
	if errors.Is(err, context.DeadlineExceeded) {
		return true
	}
	var rpcErr *RPCError
	return errors.As(err, &rpcErr) && rpcErr.Code == CodeDeadlineExceeded
}
