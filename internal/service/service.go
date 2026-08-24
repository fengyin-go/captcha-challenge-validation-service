// Package service 实现业务逻辑层。
package service

import (
	"captcha/internal/config"
	"captcha/internal/store"
	"captcha/pkg/logger"
)

type Service struct {
	store    store.Store
	log      *logger.Logger
	cfg      *config.Config
	throttle *ipThrottle
}

func New(st store.Store, log *logger.Logger, cfg *config.Config) *Service {
	return &Service{store: st, log: log, cfg: cfg, throttle: newIPThrottle()}
}
