package interceptorchain

import (
	"context"
	"errors"
	"fmt"
	"reflect"
	"strings"
	"testing"
)

func TestChainExecutionOrder(t *testing.T) {
	var trace []string
	mk := func(label string) UnaryServerInterceptor {
		return func(ctx context.Context, req any, method string, handler UnaryHandler) (any, error) {
			trace = append(trace, label+":before")
			resp, err := handler(ctx, req)
			trace = append(trace, label+":after")
			return resp, err
		}
	}

	chain := ChainUnaryInterceptors(mk("recovery"), mk("auth"), mk("errormap"))
	_, err := chain(context.Background(), "ping", "/andpad.v1.Health/Check", func(ctx context.Context, req any) (any, error) {
		trace = append(trace, "handler")
		return "pong", nil
	})
	if err != nil {
		t.Fatalf("unexpected err: %v", err)
	}

	want := []string{"recovery:before", "auth:before", "errormap:before", "handler", "errormap:after", "auth:after", "recovery:after"}
	if !reflect.DeepEqual(trace, want) {
		t.Fatalf("execution order = %v, want %v", trace, want)
	}
}

func TestFullProductionChain(t *testing.T) {
	var capturedPanic any
	public := map[string]bool{"/grpc.health.v1.Health/Check": true}

	chain := ChainUnaryInterceptors(
		RecoveryInterceptor(func(p any) { capturedPanic = p }),
		TenantAuthInterceptor(public),
		ErrorMappingInterceptor(),
	)

	t.Run("public health check bypasses tenant auth", func(t *testing.T) {
		resp, err := chain(context.Background(), nil, "/grpc.health.v1.Health/Check", func(ctx context.Context, req any) (any, error) {
			return "SERVING", nil
		})
		if err != nil || resp != "SERVING" {
			t.Fatalf("got (%v, %v), want (SERVING, nil)", resp, err)
		}
	})

	t.Run("missing tenant_id rejected with Unauthenticated", func(t *testing.T) {
		_, err := chain(context.Background(), nil, "/andpad.inspection.v1.InspectionService/Get", func(ctx context.Context, req any) (any, error) {
			t.Fatal("handler should not be called when unauthenticated")
			return nil, nil
		})
		var st *StatusError
		if !errors.As(err, &st) || st.Code != CodeUnauthenticated {
			t.Fatalf("got %v, want StatusError CodeUnauthenticated", err)
		}
	})

	t.Run("wrapped domain error mapped cleanly without leaking SQL internals", func(t *testing.T) {
		ctx := WithIncomingMetadata(context.Background(), map[string]string{"x-tenant-id": "  tenant-tokyo-01  "})

		// Case 1: Wrapped ErrDomainConflict -> CodeAborted
		_, err := chain(ctx, nil, "/andpad.inspection.v1.InspectionService/Approve", func(ctx context.Context, req any) (any, error) {
			tid, ok := TenantIDFromContext(ctx)
			if !ok || tid != "tenant-tokyo-01" {
				t.Fatalf("expected trimmed tenant-tokyo-01 in ctx, got %q", tid)
			}
			return nil, fmt.Errorf("approve stage 2: %w", ErrDomainConflict)
		})
		var st *StatusError
		if !errors.As(err, &st) || st.Code != CodeAborted {
			t.Fatalf("got %v, want CodeAborted", err)
		}

		// Case 2: Raw SQL error sanitized -> CodeInternal
		_, err = chain(ctx, nil, "/andpad.inspection.v1.InspectionService/Approve", func(ctx context.Context, req any) (any, error) {
			return nil, errors.New("mysql: Error 1054: Unknown column 'secret_salary_col' in 'field list'")
		})
		if !errors.As(err, &st) || st.Code != CodeInternal || strings.Contains(st.Message, "secret_salary_col") {
			t.Fatalf("leaked sensitive internal error or wrong code: %+v", st)
		}
	})

	t.Run("panic recovered safely without leaking secret panic value", func(t *testing.T) {
		ctx := WithIncomingMetadata(context.Background(), map[string]string{"x-tenant-id": "tenant-osaka"})
		_, err := chain(ctx, nil, "/andpad.inspection.v1.InspectionService/Approve", func(ctx context.Context, req any) (any, error) {
			panic("nil pointer dereference at db_password=supersecret")
		})
		var st *StatusError
		if !errors.As(err, &st) || st.Code != CodeInternal || st.Message != "internal server error" {
			t.Fatalf("unexpected panic response: %+v", err)
		}
		if capturedPanic == nil {
			t.Fatal("expected onPanic hook to record panic")
		}
	})
}
