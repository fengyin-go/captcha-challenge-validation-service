package model

import (
	"strings"
	"time"
)

const (
	SceneActive   = "active"
	SceneDisabled = "disabled"
)

// Scene 表示一个验证码使用场景（登录、注册、找回密码等）。
type Scene struct {
	ID          string    `json:"id"`
	Code        string    `json:"code"`
	Name        string    `json:"name"`
	Description string    `json:"description"`
	TTLSeconds  int       `json:"ttl_seconds"`
	MaxAttempts int       `json:"max_attempts"`
	CharSet     string    `json:"char_set"`
	Length      int       `json:"length"`
	Status      string    `json:"status"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

func (s *Scene) Validate() error {
	s.Code = strings.TrimSpace(s.Code)
	s.Name = strings.TrimSpace(s.Name)
	s.CharSet = strings.TrimSpace(s.CharSet)
	if s.Code == "" {
		return NewValidationError("code", "场景编码不能为空")
	}
	if s.Name == "" {
		return NewValidationError("name", "场景名称不能为空")
	}
	if s.TTLSeconds <= 0 {
		s.TTLSeconds = 300
	}
	if s.MaxAttempts <= 0 {
		s.MaxAttempts = 5
	}
	if s.CharSet == "" {
		s.CharSet = "23456789ABCDEFGHJKLMNPQRSTUVWXYZ"
	}
	s.CharSet = NormalizeCharset(s.CharSet)
	if err := ValidateCharset(s.CharSet); err != nil {
		return err
	}
	if s.Length <= 0 {
		s.Length = 6
	}
	if err := ValidateLength(s.Length); err != nil {
		return err
	}
	if s.Status == "" {
		s.Status = SceneActive
	}
	if s.Status != SceneActive && s.Status != SceneDisabled {
		return NewValidationError("status", "场景状态不合法")
	}
	return nil
}

type SceneFilter struct {
	Status  string
	Keyword string
}

func (f SceneFilter) Match(s *Scene) bool {
	if f.Status != "" && s.Status != f.Status {
		return false
	}
	if f.Keyword != "" {
		k := strings.ToLower(strings.TrimSpace(f.Keyword))
		if k != "" && !strings.Contains(strings.ToLower(s.Code), k) &&
			!strings.Contains(strings.ToLower(s.Name), k) {
			return false
		}
	}
	return true
}
