package sessionstate

import (
	"errors"
	"sync"
	"testing"
)

func TestSessionStateMachineIdempotencyAndOrdering(t *testing.T) {
	store := NewStore([]CallSession{
		{SessionID: "call-101", TenantID: "org-tokyo", State: StateScheduled, LastSeq: 1, Version: 1},
	})

	// 1. Multi-tenant isolation: khác TenantID không được phép chạm vào session!
	if _, err := store.ApplyEvent(SessionEvent{
		EventID: "ev-wrong-tenant", SessionID: "call-101", TenantID: "org-osaka", Sequence: 2, TargetState: StateRinging,
	}); !errors.Is(err, ErrSessionNotFound) {
		t.Fatalf("cross-tenant access got %v, want ErrSessionNotFound", err)
	}

	// 2. Chuyển hợp lệ Scheduled -> Active (seq=5 đến trước seq=3 do mạng trễ!)
	updated, err := store.ApplyEvent(SessionEvent{
		EventID: "ev-active", SessionID: "call-101", TenantID: "org-tokyo", Sequence: 5, TargetState: StateActive,
	})
	if err != nil || updated.State != StateActive || updated.Version != 2 || updated.LastSeq != 5 {
		t.Fatalf("got (%+v, %v), want Active v2 seq5", updated, err)
	}

	// 3. Duplicate webhook retry cùng EventID="ev-active" -> Idempotent no-op, Version giữ nguyên = 2!
	dup, err := store.ApplyEvent(SessionEvent{
		EventID: "ev-active", SessionID: "call-101", TenantID: "org-tokyo", Sequence: 5, TargetState: StateActive,
	})
	if err != nil || dup.Version != 2 {
		t.Fatalf("duplicate event should be idempotent with Version=2, got (%+v, %v)", dup, err)
	}

	// 4. Sự kiện Ringing (seq=3) đến muộn sau khi đã ở seq=5 -> bị chặn bởi ErrStaleSequence!
	if _, err := store.ApplyEvent(SessionEvent{
		EventID: "ev-late-ringing", SessionID: "call-101", TenantID: "org-tokyo", Sequence: 3, TargetState: StateRinging,
	}); !errors.Is(err, ErrStaleSequence) {
		t.Fatalf("out-of-order event got %v, want ErrStaleSequence", err)
	}

	// 5. Kết thúc cuộc gọi Active -> Ended (seq=6)
	ended, err := store.ApplyEvent(SessionEvent{
		EventID: "ev-end", SessionID: "call-101", TenantID: "org-tokyo", Sequence: 6, TargetState: StateEnded,
	})
	if err != nil || ended.State != StateEnded || ended.Version != 3 {
		t.Fatalf("expected Ended v3, got (%+v, %v)", ended, err)
	}

	// 6. Terminal state guard: đã Ended không được quay ngược về Active dù seq=7 cao hơn!
	if _, err := store.ApplyEvent(SessionEvent{
		EventID: "ev-reopen", SessionID: "call-101", TenantID: "org-tokyo", Sequence: 7, TargetState: StateActive,
	}); !errors.Is(err, ErrInvalidTransition) {
		t.Fatalf("transition out of terminal Ended got %v, want ErrInvalidTransition", err)
	}
}

func TestConcurrentDuplicateEventsSafeUnderRace(t *testing.T) {
	store := NewStore([]CallSession{
		{SessionID: "call-race", TenantID: "org-1", State: StateScheduled, LastSeq: 0, Version: 1},
	})

	var wg sync.WaitGroup
	for range 20 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			_, _ = store.ApplyEvent(SessionEvent{
				EventID:     "same-webhook-id",
				SessionID:   "call-race",
				TenantID:    "org-1",
				Sequence:    1,
				TargetState: StateActive,
			})
		}()
	}
	wg.Wait()

	got, err := store.Get("org-1", "call-race")
	if err != nil || got.Version != 2 || got.State != StateActive {
		t.Fatalf("concurrent duplicate webhooks corrupted version/state: %+v, err=%v", got, err)
	}
}
