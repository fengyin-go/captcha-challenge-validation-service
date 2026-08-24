package model

import (
	"errors"
	"fmt"
)

type VerificationWriteError struct {
	Temporary bool
	Message   string
}

func (e *VerificationWriteError) Error() string { return e.Message }

func NormalizeWriteError(err error) error {
	if err == nil {
		return nil
	}
	return errors.New(err.Error())
}

func RetryWriteKey(captchaID string, attempt int) string {
	return fmt.Sprintf("%s-%d", captchaID, attempt)
}
