package handler

import (
	"context"
	"testing"
)

func TestRegistryRegisterAndGet(t *testing.T) {
	r := NewRegistry()

	executed := false

	h := func(ctx context.Context, payload []byte) error {
		executed = true

		return nil
	}

	if err := r.Register("send_email", h); err != nil {
		t.Fatalf("failed to register handler: %v", err)
	}

	retrieved, exists := r.Get("send_email")

	if !exists {
		t.Fatal("expected handler to exist")
	}

	if err := retrieved(context.Background(), []byte(`{}`)); err != nil {
		t.Fatalf("handler execution failed: %v", err)
	}

	if !executed {
		t.Error("expected handler to be executed")
	}
}
