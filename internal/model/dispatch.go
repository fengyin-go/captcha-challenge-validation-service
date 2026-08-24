package model

import "context"

// DispatchRequest describes a retryable challenge delivery operation.
type DispatchRequest struct {
	Context     context.Context
	MaxAttempts int
	Attempt     func(context.Context) error
}

func (r DispatchRequest) RuntimeContext() context.Context {
	return context.Background()
}
