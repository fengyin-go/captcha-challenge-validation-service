package service

import (
	"context"

	"captcha/internal/model"
)

// VerificationGateway 为校验请求提供 context 编排。
//
// 每个请求必须使用自己的生命周期：绝不在请求间缓存或复用 context，
// 否则先到的请求被取消后，后到的正常校验会直接拿到 context.Canceled，
// 其业务逻辑根本无法开始。
type VerificationGateway struct{}

// Verify 用当前请求自身的 context 执行 work。
//
// 仅校验本请求的 context 是否已被取消；任何其他请求的状态
// 都不会影响本次校验。
func (g *VerificationGateway) Verify(req model.VerificationContext, work func(context.Context) error) error {
	ctx := req.Bind()
	if err := ctx.Err(); err != nil {
		return err
	}
	return work(ctx)
}
