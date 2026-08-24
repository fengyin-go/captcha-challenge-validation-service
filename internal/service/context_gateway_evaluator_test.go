package service

import (
	"context"
	"testing"

	"captcha/internal/model"
)

func TestCanceledRequestContextDoesNotPolluteNextChallenge(t *testing.T) {
	gateway := &VerificationGateway{}
	first, cancel := context.WithCancel(context.Background())
	if err := gateway.Verify(model.VerificationContext{Request: first}, func(context.Context) error { return nil }); err != nil {
		t.Fatalf("first verification failed before cancellation: %v", err)
	}
	cancel()

	called := false
	err := gateway.Verify(model.VerificationContext{Request: context.Background()}, func(ctx context.Context) error {
		called = true
		return ctx.Err()
	})
	if err != nil {
		t.Fatalf("second verification inherited the canceled request context: %v", err)
	}
	if !called {
		t.Fatal("second verification never reached its downstream work")
	}
}
