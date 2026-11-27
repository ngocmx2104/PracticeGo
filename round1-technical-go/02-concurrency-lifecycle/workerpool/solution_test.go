package workerpool

import (
	"context"
	"errors"
	"slices"
	"sync/atomic"
	"testing"
	"time"
)

func TestRunOrder(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()

	jobs := []int{1, 2, 3, 4, 5, 6, 7}
	var inflight atomic.Int32
	var maxInflight atomic.Int32

	got, err := Run(ctx, 3, jobs, func(ctx context.Context, v int) (int, error) {
		cur := inflight.Add(1)
		for {
			old := maxInflight.Load()
			if cur <= old || maxInflight.CompareAndSwap(old, cur) {
				break
			}
		}
		time.Sleep(20 * time.Millisecond)
		inflight.Add(-1)
		if err := ctx.Err(); err != nil {
			return 0, err
		}
		return v * v, nil
	})
	if err != nil {
		t.Fatal(err)
	}
	want := []int{1, 4, 9, 16, 25, 36, 49}
	if !slices.Equal(got, want) {
		t.Fatalf("got %v, want %v", got, want)
	}
	if maxInflight.Load() > 3 {
		t.Fatalf("max inflight = %d, want <= 3", maxInflight.Load())
	}
}

func TestRunCancel(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	done := make(chan struct{})
	go func() {
		defer close(done)
		_, err := Run(ctx, 2, []int{1, 2, 3}, func(ctx context.Context, v int) (int, error) {
			return v, nil
		})
		if !errors.Is(err, context.Canceled) {
			t.Errorf("err = %v, want context.Canceled", err)
		}
	}()
	select {
	case <-done:
	case <-time.After(time.Second):
		t.Fatal("Run did not return on canceled ctx")
	}
}

func TestRunFnError(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	boom := errors.New("boom")
	_, err := Run(ctx, 2, []int{1, 2, 3, 4}, func(ctx context.Context, v int) (int, error) {
		if v == 3 {
			return 0, boom
		}
		return v, nil
	})
	if !errors.Is(err, boom) {
		t.Fatalf("err = %v, want boom", err)
	}
}

func TestRunEmpty(t *testing.T) {
	got, err := Run(context.Background(), 4, nil, func(ctx context.Context, v int) (int, error) {
		return v, nil
	})
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 0 {
		t.Fatalf("got %v, want empty", got)
	}
}
