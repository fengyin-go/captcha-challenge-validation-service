package model

import "errors"

type VerificationDecisionError struct {
	Reason    string
	Temporary bool
}

func (e *VerificationDecisionError) Error() string { return e.Reason }

func NormalizeDecisionError(err error) error {
	if err == nil {
		return nil
	}
	return errors.New(err.Error())
}

func ShouldRetryDecision(err error) bool {
	var decision *VerificationDecisionError
	if errors.As(err, &decision) {
		return decision.Temporary
	}
	return true
}
