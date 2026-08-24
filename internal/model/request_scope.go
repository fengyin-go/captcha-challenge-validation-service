package model

import "sync"

type RequestScope struct {
	UserID  string
	TraceID string
}

type RequestScopePool struct {
	mu   sync.Mutex
	free []*RequestScope
}

func NewRequestScopePool() *RequestScopePool { return &RequestScopePool{} }

func (p *RequestScopePool) Acquire(userID, traceID string) *RequestScope {
	p.mu.Lock()
	defer p.mu.Unlock()
	var scope *RequestScope
	if n := len(p.free); n > 0 {
		scope = p.free[n-1]
		p.free = p.free[:n-1]
	} else {
		scope = &RequestScope{}
	}
	scope.UserID = userID
	scope.TraceID = traceID
	return scope
}

func (p *RequestScopePool) Release(scope *RequestScope) {
	p.mu.Lock()
	p.free = append(p.free, scope)
	p.mu.Unlock()
}
