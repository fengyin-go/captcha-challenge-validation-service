package model

import (
	"strings"
	"time"
)

// Rule 定义某一场景下验证码的生成与校验规则。
type Rule struct {
	ID            string    `json:"id"`
	SceneCode     string    `json:"scene_code"`
	Length        int       `json:"length"`
	ExpireSeconds int       `json:"expire_seconds"`
	CharSet       string    `json:"char_set"`
	CaseSensitive bool      `json:"case_sensitive"`
	CreatedAt     time.Time `json:"created_at"`
	UpdatedAt     time.Time `json:"updated_at"`
}

func (r *Rule) Validate() error {
	r.SceneCode = strings.TrimSpace(r.SceneCode)
	r.CharSet = strings.TrimSpace(r.CharSet)
	if r.SceneCode == "" {
		return NewValidationError("scene_code", "场景编码不能为空")
	}
	if r.Length <= 0 {
		r.Length = 6
	}
	if err := ValidateLength(r.Length); err != nil {
		return err
	}
	if r.ExpireSeconds <= 0 {
		r.ExpireSeconds = 300
	}
	if r.CharSet == "" {
		r.CharSet = "23456789ABCDEFGHJKLMNPQRSTUVWXYZ"
	}
	r.CharSet = NormalizeCharset(r.CharSet)
	if err := ValidateCharset(r.CharSet); err != nil {
		return err
	}
	return nil
}

type RuleFilter struct {
	SceneCode string
}

func (f RuleFilter) Match(r *Rule) bool {
	if f.SceneCode != "" && r.SceneCode != f.SceneCode {
		return false
	}
	return true
}
