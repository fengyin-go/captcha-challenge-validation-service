package service

import "captcha/internal/model"

type RetryEffect interface {
	Do(string)
}

type RetryWorkflow struct {
	challengeID string
	effect      RetryEffect
	views       model.AttemptViews
}

func NewRetryWorkflow(challengeID string, effect RetryEffect) *RetryWorkflow {
	return &RetryWorkflow{challengeID: challengeID, effect: effect}
}

// RunSuccessThenLateCallback 模拟「重试成功后，一次迟到的慢回调才到达」的场景。
//
// 关键约束：
//   - 外部校验动作只对终态执行一次。processing 仅是中间态，不触发副作用；
//     verified 为成功终态，触发一次后即锁死。
//   - 迟到的 processing 回调（旧版本）到达时，视图已是 verified 终态，
//     ApplyDetail/ApplyList 会拒绝回退，成功状态不被盖掉，列表与详情保持一致。
func (w *RetryWorkflow) RunSuccessThenLateCallback() {
	processing := model.VersionedAttempt{ChallengeID: w.challengeID, Version: 1, Status: "processing"}
	w.views.ApplyDetail(processing)
	w.views.ApplyList(processing)

	verified := model.VersionedAttempt{ChallengeID: w.challengeID, Version: 2, Status: "verified"}
	w.views.ApplyDetail(verified)
	w.views.ApplyList(verified)
	// 仅在抵达成功终态后执行一次外部校验动作。
	w.effect.Do(model.RetryEffectKey(w.challengeID, verified.Version))

	// 迟到的慢回调：仍是 processing 旧版本，必须被丢弃，不能盖掉 verified。
	w.views.ApplyDetail(processing)
	w.views.ApplyList(processing)
}

func (w *RetryWorkflow) Views() (model.VersionedAttempt, model.VersionedAttempt) {
	return w.views.Snapshot()
}
