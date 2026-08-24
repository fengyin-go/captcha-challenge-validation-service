package service

import (
	"sync"
	"time"
)

const (
	// maxVerifyPerIP 每个 IP 在窗口内允许的校验次数。
	maxVerifyPerIP = 10
	// throttleWindow 校验限流窗口。
	throttleWindow = time.Minute
)

type throttleEntry struct {
	count       int
	windowStart time.Time
}

// ipThrottle 限制单个 IP 在时间窗口内的校验次数，防止暴力破解。
type ipThrottle struct {
	mu      sync.Mutex
	entries map[string]*throttleEntry
}

func newIPThrottle() *ipThrottle {
	return &ipThrottle{entries: make(map[string]*throttleEntry)}
}

// allow 判断该 IP 是否允许继续校验，并记录本次尝试。
func (t *ipThrottle) allow(ip string, now time.Time, limit int, window time.Duration) bool {
	t.mu.Lock()
	defer t.mu.Unlock()
	e, ok := t.entries[ip]
	if !ok || now.Sub(e.windowStart) >= window {
		t.entries[ip] = &throttleEntry{count: 1, windowStart: now}
		return true
	}
	if e.count >= limit {
		return false
	}
	e.count++
	return true
}

// reset 清空某 IP 的限流状态（通常在校验成功后调用）。
func (t *ipThrottle) reset(ip string) {
	t.mu.Lock()
	defer t.mu.Unlock()
	delete(t.entries, ip)
}
