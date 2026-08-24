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

func (w *RetryWorkflow) RunSuccessThenLateCallback() {
	first := model.VersionedAttempt{ChallengeID: w.challengeID, Version: 1, Status: "processing"}
	w.views.ApplyDetail(first)
	w.views.ApplyList(first)
	w.effect.Do(model.RetryEffectKey(w.challengeID, 1))

	second := model.VersionedAttempt{ChallengeID: w.challengeID, Version: 2, Status: "verified"}
	w.effect.Do(model.RetryEffectKey(w.challengeID, 2))
	w.views.ApplyDetail(second)
	w.views.ApplyList(second)

	w.views.ApplyDetail(first)
}

func (w *RetryWorkflow) Views() (model.VersionedAttempt, model.VersionedAttempt) {
	return w.views.Snapshot()
}
