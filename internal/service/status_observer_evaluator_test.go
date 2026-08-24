package service

import (
	"testing"
	"time"

	"captcha/internal/config"
	"captcha/internal/model"
	"captcha/internal/store"
	"captcha/pkg/logger"
)

func TestStatusObservationUsesStableStoreSnapshot(t *testing.T) {
	st := store.NewMemoryStore()
	captcha := &model.Captcha{ID: "cap-1", SceneCode: "login", Status: model.CaptchaActive, CreatedAt: time.Now()}
	if err := st.CreateCaptcha(captcha); err != nil {
		panic(err)
	}
	svc := New(st, logger.New(), &config.Config{})
	ready := make(chan struct{})
	proceed := make(chan struct{})
	done := make(chan CaptchaStatusStats, 1)
	go func() { done <- svc.ObserveCaptchaStatus(ready, proceed) }()
	<-ready
	stored, err := st.GetCaptcha("cap-1")
	if err != nil {
		panic(err)
	}
	stored.Status = model.CaptchaVerified
	if err := st.UpdateCaptcha(stored); err != nil {
		panic(err)
	}
	close(proceed)
	stats := <-done
	if stats.Active != 1 || stats.Verified != 0 {
		t.Fatalf("status observation changed after its snapshot: active=%d verified=%d", stats.Active, stats.Verified)
	}
}
