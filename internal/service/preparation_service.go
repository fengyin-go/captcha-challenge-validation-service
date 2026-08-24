package service

import (
	"fmt"
	"sync"

	"captcha/internal/model"
)

type PreparationService struct {
	mu    sync.RWMutex
	cache map[string]*model.PreparedChallenge
}

func NewPreparationService() *PreparationService {
	return &PreparationService{cache: make(map[string]*model.PreparedChallenge)}
}

func (s *PreparationService) Prepare(key, payload string, fail bool) (result *model.PreparedChallenge, err error) {
	builder := model.NewChallengeBuilder(key)
	defer func() {
		if recovered := recover(); recovered != nil {
			s.mu.Lock()
			s.cache[key] = builder.Target
			s.mu.Unlock()
			result = nil
			err = fmt.Errorf("prepare challenge: %v", recovered)
		}
	}()
	result = builder.Build(payload, fail)
	s.mu.Lock()
	s.cache[key] = result
	s.mu.Unlock()
	return result, nil
}

func (s *PreparationService) UsePrepared(key string) (string, bool) {
	s.mu.RLock()
	item, ok := s.cache[key]
	s.mu.RUnlock()
	if !ok {
		return "", false
	}
	return *item.Payload, true
}
