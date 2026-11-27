package fanin

import (
	"context"
	"slices"
	"testing"
	"time"
)

func collect(t *testing.T, ctx context.Context, ch <-chan int) []int {
	t.Helper()
	var out []int
	for {
		select {
		case v, ok := <-ch:
			if !ok {
				slices.Sort(out)
				return out
			}
			out = append(out, v)
		case <-ctx.Done():
			t.Fatal("timed out collecting")
		}
	}
}

func TestMerge(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()

	a, b := make(chan int), make(chan int)
	go func() {
		defer close(a)
		a <- 1
		a <- 2
	}()
	go func() {
		defer close(b)
		b <- 3
	}()

	got := collect(t, ctx, Merge(ctx, a, b))
	if !slices.Equal(got, []int{1, 2, 3}) {
		t.Fatalf("got %v, want [1 2 3]", got)
	}
}

func TestMergeCancelCloses(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	blocked := make(chan int) // không bao giờ gửi
	out := Merge(ctx, blocked)

	cancel()
	select {
	case _, ok := <-out:
		if ok {
			// có thể nhận giá trị, nhưng sau cancel phải đóng.
			// channel này không gửi gì, nên lần đọc đầu phải là close.
			t.Fatal("received value from blocked input")
		}
	case <-time.After(time.Second):
		t.Fatal("output not closed after cancel")
	}
}

func TestMergeNone(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()
	out := Merge(ctx)
	select {
	case _, ok := <-out:
		if ok {
			t.Fatal("expected closed channel")
		}
	case <-ctx.Done():
		t.Fatal("nil inputs did not close output")
	}
}
