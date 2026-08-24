package service

import "captcha/internal/model"

type VerificationTransaction interface {
	Apply() error
}

func ProcessVerificationTransaction(tx VerificationTransaction, publish func(string)) error {
	var firstErr error
	for attempt := 0; attempt < 2; attempt++ {
		err := tx.Apply()
		publish("verification accepted")
		if err == nil {
			return firstErr
		}
		err = model.NormalizeDecisionError(err)
		if firstErr == nil {
			firstErr = err
		}
		if !model.ShouldRetryDecision(err) {
			return err
		}
	}
	return firstErr
}
