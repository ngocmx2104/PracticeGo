package streamcontrol

import (
	"context"
	"io"
)

// ErrStreamEOF đại diện cho io.EOF khi RecvStream kết thúc bình thường.
var ErrStreamEOF = io.EOF

// RecvStream mô phỏng grpc.ServerStreamingClient / BidiStream phía đọc.
// Recv trả (item, nil) hoặc (zero, io.EOF) khi hết dữ liệu.
type RecvStream[In any] interface {
	Recv() (In, error)
}

// SendStream mô phỏng grpc.ServerStreamingServer phía gửi kèm flow control.
type SendStream[Out any] interface {
	Send(Out) error
}

// RelayBounded đọc dữ liệu từ src, xử lý đồng thời tối đa bằng maxInFlight worker thông qua transform,
// và gửi kết quả sang dst với bộ đệm tối đa maxInFlight phần tử (Bounded-memory backpressure —
// tuyệt đối KHÔNG đọc toàn bộ stream vào slice trong RAM!).
//
// Yêu cầu:
// - Không cần giữ thứ tự đầu ra, nhưng MỌI phần tử hợp lệ phải được Send đúng 1 lần khi không có lỗi.
// - Nếu ctx bị hủy, hoặc transform trả lỗi, hoặc dst.Send trả lỗi, hoặc src.Recv trả lỗi khác io.EOF:
//   dừng toàn bộ pipeline, trả về lỗi đầu tiên (ưu tiên ctx.Err() nếu ctx đã hủy) và ĐỢI toàn bộ
//   worker goroutines kết thúc sạch trước khi hàm return (không rò rỉ goroutine, không send vào closed channel).
// - Lưu ý: SendStream.Send trong gRPC KHÔNG an toàn khi gọi đồng thời từ nhiều goroutine!
//   Bạn phải đảm bảo chỉ có duy nhất 1 goroutine gọi dst.Send (hoặc đồng bộ hóa chặt chẽ).
func RelayBounded[In any, Out any](
	ctx context.Context,
	maxInFlight int,
	src RecvStream[In],
	dst SendStream[Out],
	transform func(context.Context, In) (Out, error),
) error {
	panic("implement me")
}
