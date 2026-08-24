package model

import (
	"time"
)

const (
	CaptchaActive   = "active"
	CaptchaVerified = "verified"
	CaptchaExpired  = "expired"
)

// Captcha 表示一条已生成的验证码。
type Captcha struct {
	ID         string     `json:"id"`
	SceneCode  string     `json:"scene_code"`
	Code       string     `json:"code"`
	ExpiresAt  time.Time  `json:"expires_at"`
	Attempts   int        `json:"attempts"`
	Status     string     `json:"status"`
	CreatedAt  time.Time  `json:"created_at"`
	VerifiedAt *time.Time `json:"verified_at"`
}

// IsExpiredAt 判断在给定时刻是否已过期。
func (c *Captcha) IsExpiredAt(now time.Time) bool {
	return now.After(c.ExpiresAt)
}

// CanTransition 校验状态机：active→verified / active→expired。
func CanTransition(from, to string) bool {
	switch from {
	case CaptchaActive:
		return to == CaptchaVerified || to == CaptchaExpired
	case CaptchaVerified:
		return false
	case CaptchaExpired:
		return false
	default:
		return false
	}
}

type CaptchaFilter struct {
	SceneCode string
	Status    string
}

func (f CaptchaFilter) Match(c *Captcha) bool {
	if f.SceneCode != "" && c.SceneCode != f.SceneCode {
		return false
	}
	if f.Status != "" && c.Status != f.Status {
		return false
	}
	return true
}
