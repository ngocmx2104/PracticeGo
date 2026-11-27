package txrouting

import (
	"context"
	"errors"
)

type NodeRole string

const (
	RoleWriter NodeRole = "WRITER"
	RoleReader NodeRole = "READER"
)

// FakeTx mô phỏng *sql.Tx / *sqlx.Tx đã ghim cố định vào Aurora Writer instance.
type FakeTx struct {
	ID        string
	Committed bool
	RolledBack bool
}

// ClusterRouter định tuyến truy vấn giữa Aurora Writer endpoint và Reader endpoint,
// đồng thời quản lý giao dịch xuyên qua nhiều Repository mà tầng UseCase không cần biết về SQL.
type ClusterRouter struct {
	nextSeq int
}

func NewClusterRouter() *ClusterRouter {
	return &ClusterRouter{}
}

// WithForceWriter đánh dấu context buộc các thao tác ĐỌC sau đó phải đi vào WRITER
// (giải quyết bài toán Read-Your-Own-Writes ngay sau khi user vừa cập nhật dữ liệu,
// tránh đọc phải dữ liệu cũ do Aurora Replica Lag ~10-50ms!).
func WithForceWriter(ctx context.Context) context.Context {
	panic("implement me")
}

// RunInTx thực thi fn bên trong một Transaction trên Aurora WRITER:
// 1. Nếu trong ctx ĐÃ CÓ sẵn *FakeTx (nested call từ UseCase A gọi sang UseCase B):
//    TÁI SỬ DỤNG luôn transaction đó, không mở mới, và KHÔNG tự Commit/Rollback ở tầng con
//    (chỉ tầng mở ngoài cùng mới Commit nếu nil error, hoặc Rollback nếu có error / panic!).
// 2. Nếu chưa có *FakeTx trong ctx:
//    Tạo FakeTx mới, gắn vào ctx, gọi fn(txCtx):
//    - Nếu fn panic: Rollback rồi re-panic!
//    - Nếu fn trả err != nil: Rollback và trả về err.
//    - Nếu fn trả nil: Commit và trả về nil.
func (r *ClusterRouter) RunInTx(ctx context.Context, fn func(txCtx context.Context) error) error {
	panic("implement me")
}

// ResolveReadTarget quyết định một câu lệnh SELECT nên đi vào WRITER hay READER dựa trên ctx:
// - Nếu ctx đang nằm trong một Transaction (RunInTx) -> bắt buộc trả (RoleWriter, currentTx, nil).
// - Nếu ctx được gắn cờ WithForceWriter(ctx) -> trả (RoleWriter, nil, nil).
// - Mặc định các trường hợp đọc thông thường -> trả (RoleReader, nil, nil).
// - Nếu ctx đã bị cancel/timeout -> trả ("", nil, ctx.Err()).
func (r *ClusterRouter) ResolveReadTarget(ctx context.Context) (NodeRole, *FakeTx, error) {
	panic("implement me")
}

var ErrSimulatedFailure = errors.New("simulated repository failure")
