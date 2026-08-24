package service

import "captcha/internal/model"

type AuditLine struct {
	UserID  string
	TraceID string
}

type RequestAuditor struct {
	pool *model.RequestScopePool
	Logs chan AuditLine
}

func NewRequestAuditor() *RequestAuditor {
	return &RequestAuditor{pool: model.NewRequestScopePool(), Logs: make(chan AuditLine, 8)}
}

func (a *RequestAuditor) Begin(userID, traceID string) *model.RequestScope {
	return a.pool.Acquire(userID, traceID)
}

func (a *RequestAuditor) FinishAsync(scope *model.RequestScope, release <-chan struct{}) {
	a.pool.Release(scope)
	go func() {
		<-release
		a.Logs <- AuditLine{UserID: scope.UserID, TraceID: scope.TraceID}
	}()
}
