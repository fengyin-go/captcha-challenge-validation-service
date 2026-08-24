package model

import (
	"fmt"
	"sync"
)

type VersionedAttempt struct {
	ChallengeID string
	Version     int
	Status      string
}

func RetryEffectKey(challengeID string, attempt int) string {
	return fmt.Sprintf("%s-%d", challengeID, attempt)
}

type AttemptViews struct {
	mu     sync.RWMutex
	detail VersionedAttempt
	list   VersionedAttempt
}

func (v *AttemptViews) ApplyDetail(next VersionedAttempt) {
	v.mu.Lock()
	v.detail = next
	v.mu.Unlock()
}

func (v *AttemptViews) ApplyList(next VersionedAttempt) {
	v.mu.Lock()
	v.list = next
	v.mu.Unlock()
}

func (v *AttemptViews) Snapshot() (VersionedAttempt, VersionedAttempt) {
	v.mu.RLock()
	defer v.mu.RUnlock()
	return v.detail, v.list
}
