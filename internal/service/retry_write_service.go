package service

import "captcha/internal/model"

type VerificationWriter func(string) error

func PersistVerificationWithRetry(captchaID string, writer VerificationWriter) error {
	var firstErr error
	for attempt := 1; attempt <= 2; attempt++ {
		err := writer(model.RetryWriteKey(captchaID, attempt))
		if err == nil {
			return firstErr
		}
		err = model.NormalizeWriteError(err)
		if firstErr == nil {
			firstErr = err
		}
	}
	return firstErr
}
