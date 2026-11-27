package txrouting

import (
	"context"
	"errors"
	"testing"
)

func TestReadRoutingDefaultAndForceWriter(t *testing.T) {
	r := NewClusterRouter()

	role, tx, err := r.ResolveReadTarget(context.Background())
	if err != nil || role != RoleReader || tx != nil {
		t.Fatalf("default read = (%s, %v, %v), want (READER, nil, nil)", role, tx, err)
	}

	stickyCtx := WithForceWriter(context.Background())
	role, tx, err = r.ResolveReadTarget(stickyCtx)
	if err != nil || role != RoleWriter || tx != nil {
		t.Fatalf("force-writer read = (%s, %v, %v), want (WRITER, nil, nil)", role, tx, err)
	}
}

func TestRunInTxCommitRollbackAndNestedReuse(t *testing.T) {
	r := NewClusterRouter()

	var outerTx, innerTx *FakeTx
	err := r.RunInTx(context.Background(), func(ctx1 context.Context) error {
		role, tx1, err := r.ResolveReadTarget(ctx1)
		if err != nil || role != RoleWriter || tx1 == nil {
			t.Fatalf("inside tx expected WRITER + non-nil tx, got (%s, %v, %v)", role, tx1, err)
		}
		outerTx = tx1

		// Nested RunInTx phải dùng lại cùng 1 transaction và chưa được commit sớm!
		if err := r.RunInTx(ctx1, func(ctx2 context.Context) error {
			_, tx2, _ := r.ResolveReadTarget(ctx2)
			innerTx = tx2
			return nil
		}); err != nil {
			return err
		}
		if outerTx != innerTx {
			t.Fatal("nested RunInTx must reuse existing transaction in context")
		}
		if outerTx.Committed {
			t.Fatal("inner RunInTx must NOT commit the outer transaction prematurely")
		}
		return nil
	})
	if err != nil {
		t.Fatalf("unexpected err: %v", err)
	}
	if !outerTx.Committed || outerTx.RolledBack {
		t.Fatalf("expected outerTx committed=true rolledBack=false, got %+v", outerTx)
	}

	// Kiểm tra Rollback khi UseCase trả lỗi
	var failedTx *FakeTx
	err = r.RunInTx(context.Background(), func(ctx context.Context) error {
		_, failedTx, _ = r.ResolveReadTarget(ctx)
		return ErrSimulatedFailure
	})
	if !errors.Is(err, ErrSimulatedFailure) || failedTx == nil || !failedTx.RolledBack || failedTx.Committed {
		t.Fatalf("expected rollback on error, got err=%v tx=%+v", err, failedTx)
	}
}

func TestRunInTxRollsBackOnPanicAndRepanics(t *testing.T) {
	r := NewClusterRouter()
	var panickedTx *FakeTx

	defer func() {
		if rec := recover(); rec == nil {
			t.Fatal("expected panic to be re-thrown after rollback")
		}
		if panickedTx == nil || !panickedTx.RolledBack || panickedTx.Committed {
			t.Fatalf("expected transaction rollback on panic, got %+v", panickedTx)
		}
	}()

	_ = r.RunInTx(context.Background(), func(ctx context.Context) error {
		_, panickedTx, _ = r.ResolveReadTarget(ctx)
		panic("unexpected nil pointer in usecase")
	})
}
