package sessionstate

import (
	"errors"
	"sync"
)

// State mô phỏng vòng đời một phiên gọi Video Call công trường từ xa (ANDPAD Remote Inspection).
type State int

const (
	StateScheduled State = iota + 1
	StateRinging
	StateActive
	StateEnded
)

var (
	ErrSessionNotFound     = errors.New("session not found")
	ErrInvalidTransition   = errors.New("invalid state transition")
	ErrStaleSequence       = errors.New("out-of-order stale event sequence")
	ErrOptimisticConflict  = errors.New("optimistic lock version conflict")
)

type CallSession struct {
	SessionID   string
	TenantID    string
	State       State
	LastSeq     uint64 // Số thứ tự sự kiện mới nhất từ hệ thống signaling / webhook
	Version     int64  // Cột version cho Optimistic Locking dưới MySQL
}

type SessionEvent struct {
	EventID     string // Unique ID của webhook/event để đảm bảo Idempotency!
	SessionID   string
	TenantID    string
	Sequence    uint64 // Thứ tự phát sinh sự kiện ở nguồn (tăng dần > 0)
	TargetState State
}

// Store mô phỏng bảng MySQL `call_sessions` + bảng `processed_events` trong cùng 1 ACID Transaction.
type Store struct {
	mu        sync.Mutex
	sessions  map[string]CallSession
	processed map[string]bool
}

func NewStore(initial []CallSession) *Store {
	m := make(map[string]CallSession, len(initial))
	for _, s := range initial {
		m[s.TenantID+":"+s.SessionID] = s
	}
	return &Store{
		sessions:  m,
		processed: make(map[string]bool),
	}
}

func (s *Store) Get(tenantID, sessionID string) (CallSession, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	sess, ok := s.sessions[tenantID+":"+sessionID]
	if !ok {
		return CallSession{}, ErrSessionNotFound
	}
	return sess, nil
}

// ApplyEvent xử lý sự kiện chuyển trạng thái phiên gọi đảm bảo 4 tính chất sống còn trong hệ phân tán
// (bài toán thực tế của cả ZaloPay Disbursement lẫn ANDPAD Video Call Session State):
//
// 1. Multi-tenant Isolation: Phiên gọi được tra cứu chặt theo cặp (TenantID, SessionID). Không khớp -> ErrSessionNotFound.
// 2. Idempotency: Nếu EventID đã từng được xử lý thành công trước đó -> trả về trạng thái hiện tại của phiên và nil error (KHÔNG tăng Version lần nữa!).
// 3. Chống sự kiện đến trễ / sai thứ tự (Out-of-Order): Nếu ev.Sequence <= session.LastSeq -> trả ErrStaleSequence (không ghi nhận vào processed để tránh nuốt nhầm nếu cấu hình sai, hoặc từ chối cập nhật).
// 4. Quy tắc chuyển trạng thái hợp lệ (State Machine):
//    - StateScheduled -> StateRinging, StateActive, hoặc StateEnded (hủy trước khi gọi)
//    - StateRinging   -> StateActive hoặc StateEnded
//    - StateActive    -> StateEnded
//    - StateEnded     -> KHÔNG ĐƯỢC chuyển sang bất kỳ trạng thái nào khác (terminal state)!
//    (Lưu ý: nếu ev.TargetState == session.State hiện tại và Sequence > LastSeq -> cho phép cập nhật LastSeq, tăng Version +1 và đánh dấu EventID đã xử lý).
//    Mọi chuyển đổi trái quy tắc trên -> trả ErrInvalidTransition.
// 5. Khi hợp lệ: cập nhật State, LastSeq = ev.Sequence, Version = Version + 1, đánh dấu EventID đã xử lý một cách nguyên tử (atomic).
func (s *Store) ApplyEvent(ev SessionEvent) (CallSession, error) {
	panic("implement me")
}
