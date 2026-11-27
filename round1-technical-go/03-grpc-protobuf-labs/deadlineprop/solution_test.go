package deadlineprop

import (
	"context"
	"errors"
	"sync/atomic"
	"testing"
	"time"
)

func TestFailFastWhenBudgetTooSmall(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Millisecond)
	defer cancel()

	called := false
	_, err := InvokeWithPolicy(ctx, CallPolicy{
		MinRemainingBudget: 50 * time.Millisecond,
		MaxAttempts:        3,
		IsIdempotent:       true,
	}, func(ctx context.Context) (string, error) {
		called = true
		return "ok", nil
	})

	if called {
		t.Fatal("downstream fn should NOT be called when remaining deadline < MinRemainingBudget")
	}
	if !IsDeadlineExceeded(err) {
		t.Fatalf("got err %v, want DeadlineExceeded", err)
	}
}

func TestIdempotentRetriesUnavailableThenSucceeds(t *testing.T) {
	var attempts atomic.Int32
	got, err := InvokeWithPolicy(context.Background(), CallPolicy{
		MaxAttempts:       3,
		InitialBackoff:    5 * time.Millisecond,
		PerAttemptTimeout: 50 * time.Millisecond,
		IsIdempotent:      true,
	}, func(ctx context.Context) (int, error) {
		n := attempts.Add(1)
		if n < 3 {
			return 0, &RPCError{Code: CodeUnavailable, Msg: "pod restarting"}
		}
		return 42, nil
	})
	if err != nil || got != 42 || attempts.Load() != 3 {
		t.Fatalf("got (%d, %v) in %d attempts, want (42, nil) in 3 attempts", got, err, attempts.Load())
	}
}

func TestNonIdempotentNeverRetries(t *testing.T) {
	var attempts atomic.Int32
	_, err := InvokeWithPolicy(context.Background(), CallPolicy{
		MaxAttempts:    3,
		InitialBackoff: 5 * time.Millisecond,
		IsIdempotent:   false, // VD: CreateOrder không có Idempotency-Key
	}, func(ctx context.Context) (string, error) {
		attempts.Add(1)
		return "", &RPCError{Code: CodeUnavailable, Msg: "connection reset"}
	})
	if err == nil || attempts.Load() != 1 {
		t.Fatalf("expected exactly 1 attempt for non-idempotent RPC, got %d (err=%v)", attempts.Load(), err)
	}
}

func TestNonRetryableCodeStopsImmediately(t *testing.T) {
	var attempts atomic.Int32
	_, err := InvokeWithPolicy(context.Background(), CallPolicy{
		MaxAttempts:    4,
		InitialBackoff: 5 * time.Millisecond,
		IsIdempotent:   true,
	}, func(ctx context.Context) (string, error) {
		attempts.Add(1)
		return "", &RPCError{Code: CodeInvalidArgument, Msg: "bad field"}
	})
	var rpcErr *RPCError
	if !errors.As(err, &rpcErr) || rpcErr.Code != CodeInvalidArgument || attempts.Load() != 1 {
		t.Fatalf("expected immediate InvalidArgument after 1 attempt, got attempts=%d err=%v", attempts.Load(), err)
	}
}

func TestContextCancelAbortsBackoffImmediately(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	go func() {
		time.Sleep(15 * time.Millisecond)
		cancel()
	}()

	start := time.Now()
	_, err := InvokeWithPolicy(ctx, CallPolicy{
		MaxAttempts:    3,
		InitialBackoff: 5 * time.Second, // Rất dài để kiểm tra không dùng time.Sleep cứng!
		IsIdempotent:   true,
	}, func(ctx context.Context) (string, error) {
		return "", &RPCError{Code: CodeUnavailable, Msg: "transient"}
	})

	elapsed := time.Since(start)
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("got err %v, want context.Canceled", err)
	}
	if elapsed > 300*time.Millisecond {
		t.Fatalf("backoff blocked after ctx cancel: took %v", elapsed)
	}
}
