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

// isTerminal 报告给定状态是否为终态：一旦到达即不可被更旧的回调回退。
// 与 Captcha 状态机 CanTransition 保持一致——verified 为终态。
func isTerminal(status string) bool {
	return status == CaptchaVerified || status == CaptchaExpired
}

type AttemptViews struct {
	mu     sync.RWMutex
	detail VersionedAttempt
	list   VersionedAttempt
}

// ApplyDetail 应用最新的详情视图。若当前已是终态（verified/expired），
// 则拒绝任何更低版本或非终态的回退，避免迟到的慢回调盖掉成功结果。
func (v *AttemptViews) ApplyDetail(next VersionedAttempt) {
	v.mu.Lock()
	defer v.mu.Unlock()
	if shouldReject(v.detail, next) {
		return
	}
	v.detail = next
}

// ApplyList 应用最新的列表视图，规则同 ApplyDetail，确保列表与详情一致。
func (v *AttemptViews) ApplyList(next VersionedAttempt) {
	v.mu.Lock()
	defer v.mu.Unlock()
	if shouldReject(v.list, next) {
		return
	}
	v.list = next
}

// shouldReject 判断当前视图是否应拒绝被 next 覆盖：
//   - 当前为终态时，只接受同等或更高版本且同为终态的更新；
//   - 否则按版本号单调递增，旧回调（更低版本）一律丢弃。
func shouldReject(current, next VersionedAttempt) bool {
	if isTerminal(current.Status) {
		// 已是终态：禁止回退到非终态，也禁止低版本回写。
		if !isTerminal(next.Status) || next.Version < current.Version {
			return true
		}
		return false
	}
	return next.Version < current.Version
}

func (v *AttemptViews) Snapshot() (VersionedAttempt, VersionedAttempt) {
	v.mu.RLock()
	defer v.mu.RUnlock()
	return v.detail, v.list
}
