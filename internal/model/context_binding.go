package model

import "context"

// VerificationContext 封装一次校验请求自身的上下文。
type VerificationContext struct {
	Request context.Context
}

// Bind 返回本次校验请求应当使用的 context。
//
// 关键约束：每个请求必须使用自己的生命周期。这里绝不复用、
// 也不缓存任何其他请求的 context——否则前者一旦被取消，
// 后续请求会直接拿到 context.Canceled，校验逻辑根本无法开始。
func (v VerificationContext) Bind() context.Context {
	if v.Request == nil {
		return context.Background()
	}
	return v.Request
}
