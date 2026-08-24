package store

import (
	"sync"

	"captcha/internal/model"
)

// MemoryStore 使用内存 map 存储全部实体。
type MemoryStore struct {
	mu            sync.RWMutex
	scenes        map[string]*model.Scene
	captchas      map[string]*model.Captcha
	verifications map[string]*model.VerificationRecord
	rules         map[string]*model.Rule
}

func NewMemoryStore() *MemoryStore {
	return &MemoryStore{
		scenes:        make(map[string]*model.Scene),
		captchas:      make(map[string]*model.Captcha),
		verifications: make(map[string]*model.VerificationRecord),
		rules:         make(map[string]*model.Rule),
	}
}

var _ Store = (*MemoryStore)(nil)
