package streamcontrol

import (
	"context"
	"errors"
	"io"
	"runtime"
	"sort"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

type sliceRecv struct {
	mu    sync.Mutex
	items []int
	idx   int
}

func (s *sliceRecv) Recv() (int, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.idx >= len(s.items) {
		return 0, io.EOF
	}
	v := s.items[s.idx]
	s.idx++
	return v, nil
}

// safeCheckSender phát hiện ngay nếu có 2 goroutine gọi Send() cùng lúc (vi phạm contract của gRPC Stream!).
type safeCheckSender struct {
	inSend atomic.Int32
	mu     sync.Mutex
	out    []int
	failAt int
}

func (s *safeCheckSender) Send(v int) error {
	if s.inSend.Add(1) > 1 {
		panic("concurrent Send() detected on gRPC stream — violates grpc.ServerStream safety!")
	}
	defer s.inSend.Add(-1)

	time.Sleep(time.Millisecond)
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.failAt > 0 && len(s.out)+1 >= s.failAt {
		return errors.New("client disconnected: broken pipe")
	}
	s.out = append(s.out, v)
	return nil
}

func TestRelayBoundedSuccessAndConcurrencyBound(t *testing.T) {
	const total = 40
	const limit = 4

	items := make([]int, total)
	want := make([]int, total)
	for i := range total {
		items[i] = i + 1
		want[i] = (i + 1) * 10
	}

	var active, peak atomic.Int32
	src := &sliceRecv{items: items}
	dst := &safeCheckSender{}

	err := RelayBounded(context.Background(), limit, src, dst, func(ctx context.Context, v int) (int, error) {
		cur := active.Add(1)
		for {
			p := peak.Load()
			if cur <= p || peak.CompareAndSwap(p, cur) {
				break
			}
		}
		defer active.Add(-1)
		time.Sleep(2 * time.Millisecond)
		return v * 10, nil
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if peak.Load() > limit {
		t.Fatalf("concurrency exceeded maxInFlight: peak=%d, limit=%d", peak.Load(), limit)
	}

	sort.Ints(dst.out)
	if len(dst.out) != len(want) {
		t.Fatalf("received %d items, want %d", len(dst.out), len(want))
	}
	for i := range want {
		if dst.out[i] != want[i] {
			t.Fatalf("mismatch at %d: got %d, want %d", i, dst.out[i], want[i])
		}
	}
}

func TestRelayBoundedNoGoroutineLeakOnSendError(t *testing.T) {
	before := runtime.NumGoroutine()

	items := make([]int, 200)
	for i := range items {
		items[i] = i
	}
	src := &sliceRecv{items: items}
	dst := &safeCheckSender{failAt: 5}

	err := RelayBounded(context.Background(), 6, src, dst, func(ctx context.Context, v int) (int, error) {
		select {
		case <-ctx.Done():
			return 0, ctx.Err()
		case <-time.After(5 * time.Millisecond):
			return v, nil
		}
	})
	if err == nil {
		t.Fatal("expected error when Send fails")
	}

	time.Sleep(30 * time.Millisecond)
	after := runtime.NumGoroutine()
	if after > before+2 {
		t.Fatalf("possible goroutine leak: before=%d, after=%d", before, after)
	}
}
