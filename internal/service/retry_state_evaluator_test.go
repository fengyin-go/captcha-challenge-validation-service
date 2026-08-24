package service

import "testing"

type deduplicatingEffect struct {
	keys  map[string]struct{}
	calls int
}

func (e *deduplicatingEffect) Do(key string) {
	if _, exists := e.keys[key]; exists {
		return
	}
	e.keys[key] = struct{}{}
	e.calls++
}

func TestLateRetryCallbackCannotRegressVerifiedChallenge(t *testing.T) {
	effect := &deduplicatingEffect{keys: make(map[string]struct{})}
	workflow := NewRetryWorkflow("cap-10", effect)
	workflow.RunSuccessThenLateCallback()
	detail, list := workflow.Views()
	if effect.calls != 1 {
		t.Fatalf("verification retry performed the external effect %d times; want 1", effect.calls)
	}
	if detail.Status != "verified" || list.Status != "verified" {
		t.Fatalf("late callback regressed challenge views: detail=%q list=%q", detail.Status, list.Status)
	}
	if detail.Version != 2 || list.Version != 2 {
		t.Fatalf("challenge views kept stale versions: detail=%d list=%d", detail.Version, list.Version)
	}
}
