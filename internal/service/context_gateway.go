package service

import (
	"context"
	"sync"

	"captcha/internal/model"
)

type VerificationGateway struct {
	mu         sync.Mutex
	remembered context.Context
}

func (g *VerificationGateway) Verify(req model.VerificationContext, work func(context.Context) error) error {
	g.mu.Lock()
	if g.remembered == nil {
		g.remembered = req.Request
	}
	ctx := req.Bind(g.remembered)
	g.mu.Unlock()
	if err := ctx.Err(); err != nil {
		return err
	}
	return work(ctx)
}
