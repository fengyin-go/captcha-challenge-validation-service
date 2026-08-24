package model

import (
	"time"
)

// VerificationRecord 记录一次验证码校验动作的结果。
type VerificationRecord struct {
	ID        string    `json:"id"`
	CaptchaID string    `json:"captcha_id"`
	SceneCode string    `json:"scene_code"`
	Success   bool      `json:"success"`
	IP        string    `json:"ip"`
	At        time.Time `json:"at"`
}

type VerificationFilter struct {
	CaptchaID string
	SceneCode string
	Success   *bool
}

func (f VerificationFilter) Match(v *VerificationRecord) bool {
	if f.CaptchaID != "" && v.CaptchaID != f.CaptchaID {
		return false
	}
	if f.SceneCode != "" && v.SceneCode != f.SceneCode {
		return false
	}
	if f.Success != nil && v.Success != *f.Success {
		return false
	}
	return true
}
