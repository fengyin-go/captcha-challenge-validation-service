package model

import "context"

type VerificationContext struct {
	Request context.Context
}

func (v VerificationContext) Bind(cached context.Context) context.Context {
	if cached != nil {
		return cached
	}
	if v.Request == nil {
		return context.Background()
	}
	return v.Request
}
