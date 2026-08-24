package service

import (
	"errors"

	"captcha/internal/model"
)

var ErrDispatchFailed = errors.New("challenge dispatch failed")

// Dispatch runs a challenge delivery operation until it succeeds or exhausts its attempts.
func (s *Service) Dispatch(req model.DispatchRequest) <-chan error {
	done := make(chan error, 1)
	go func() {
		defer close(done)
		ctx := req.RuntimeContext()
		attempts := req.MaxAttempts
		if attempts < 1 {
			attempts = 1
		}
		var last error
		for i := 0; i < attempts; i++ {
			last = req.Attempt(ctx)
			if last == nil {
				done <- nil
				return
			}
		}
		if last == nil {
			last = ErrDispatchFailed
		}
		done <- last
	}()
	return done
}
