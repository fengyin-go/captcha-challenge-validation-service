// Package store 定义数据访问接口与内存实现。
package store

import (
	"errors"

	"captcha/internal/model"
)

var (
	ErrNotFound = errors.New("记录不存在")
	ErrConflict = errors.New("记录已存在或状态冲突")
)

// Store 聚合全部实体的数据访问方法，便于测试时替换实现。
type Store interface {
	CreateScene(s *model.Scene) error
	GetScene(id string) (*model.Scene, error)
	GetSceneByCode(code string) (*model.Scene, error)
	ListScenes() []*model.Scene
	UpdateScene(s *model.Scene) error
	DeleteScene(id string) error

	CreateCaptcha(c *model.Captcha) error
	GetCaptcha(id string) (*model.Captcha, error)
	ListCaptchas() []*model.Captcha
	UpdateCaptcha(c *model.Captcha) error
	DeleteCaptcha(id string) error

	CreateVerification(v *model.VerificationRecord) error
	// CreateVerificationIfAbsent 幂等写入：ID 已存在则返回既有记录，否则插入。
	// 供校验记录重试落库使用，避免重复写入。
	CreateVerificationIfAbsent(v *model.VerificationRecord) (*model.VerificationRecord, error)
	GetVerification(id string) (*model.VerificationRecord, error)
	ListVerifications() []*model.VerificationRecord

	CreateRule(r *model.Rule) error
	GetRule(id string) (*model.Rule, error)
	ListRules() []*model.Rule
	UpdateRule(r *model.Rule) error
	DeleteRule(id string) error
}
