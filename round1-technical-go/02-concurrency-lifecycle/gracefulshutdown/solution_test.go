package gracefulshutdown

import (
	"context"
	"errors"
	"reflect"
	"sync"
	"testing"
	"time"
)

func TestShutdownLIFOOrder(t *testing.T) {
	m := NewManager()
	var mu sync.Mutex
	var order []string

	m.Register("mysql-pool", func(ctx context.Context) error {
		mu.Lock()
		order = append(order, "mysql-pool")
		mu.Unlock()
		return nil
	})
	m.Register("outbox-worker", func(ctx context.Context) error {
		mu.Lock()
		order = append(order, "outbox-worker")
		mu.Unlock()
		return nil
	})
	m.Register("grpc-server", func(ctx context.Context) error {
		mu.Lock()
		order = append(order, "grpc-server")
		mu.Unlock()
		return nil
	})

	if err := m.Shutdown(context.Background(), time.Second); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	want := []string{"grpc-server", "outbox-worker", "mysql-pool"}
	if !reflect.DeepEqual(order, want) {
		t.Fatalf("shutdown order = %v, want LIFO %v", order, want)
	}
}

func TestShutdownContinuesWhenHookErrorsOrHangs(t *testing.T) {
	m := NewManager()
	dbClosed := false
	errWorker := errors.New("worker flush failed")

	m.Register("mysql-pool", func(ctx context.Context) error {
		dbClosed = true
		return nil
	})
	m.Register("broken-worker", func(ctx context.Context) error {
		return errWorker
	})
	m.Register("hung-grpc-stream", func(ctx context.Context) error {
		// Giả lập stream treo không lắng nghe ctx.Done()
		time.Sleep(5 * time.Second)
		return nil
	})

	start := time.Now()
	err := m.Shutdown(context.Background(), 60*time.Millisecond)
	elapsed := time.Since(start)

	if elapsed > 500*time.Millisecond {
		t.Fatalf("Shutdown blocked on hung hook: took %v", elapsed)
	}
	if !dbClosed {
		t.Fatal("mysql-pool must still be closed even after earlier hooks timed out or failed")
	}
	if !errors.Is(err, errWorker) || !errors.Is(err, context.DeadlineExceeded) {
		t.Fatalf("expected joined error containing errWorker and DeadlineExceeded, got: %v", err)
	}
}
