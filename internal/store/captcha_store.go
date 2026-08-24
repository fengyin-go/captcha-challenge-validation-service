package store

import "captcha/internal/model"

func (s *MemoryStore) CreateCaptcha(c *model.Captcha) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.captchas[c.ID] = c
	return nil
}

// GetCaptcha 返回指定验证码的副本快照。
//
// 返回值拷贝而非存储内部指针，确保调用方对返回值的修改不会回写存储、
// 也不会影响其他正在进行的读操作（如统计），避免别名导致的脏读。
func (s *MemoryStore) GetCaptcha(id string) (*model.Captcha, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	c, ok := s.captchas[id]
	if !ok {
		return nil, ErrNotFound
	}
	cp := *c
	return &cp, nil
}

// ListCaptchas 返回全部验证码的副本快照。
//
// 这里拷贝的是值而非返回存储内部的指针，目的是让调用方拿到一份
// 独立快照：后续对验证码的更新（例如校验时把状态置为 verified）
// 不会回过头改写这次返回的结果，从而保证统计等读操作看到的
// 是调用时刻的一致视图，避免“active 被算成 verified”这类别名问题。
func (s *MemoryStore) ListCaptchas() []*model.Captcha {
	s.mu.RLock()
	defer s.mu.RUnlock()
	list := make([]*model.Captcha, 0, len(s.captchas))
	for _, c := range s.captchas {
		cp := *c // 浅拷贝值，使快照与存储内部对象互不影响
		list = append(list, &cp)
	}
	return list
}

func (s *MemoryStore) UpdateCaptcha(c *model.Captcha) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.captchas[c.ID]; !ok {
		return ErrNotFound
	}
	s.captchas[c.ID] = c
	return nil
}

func (s *MemoryStore) DeleteCaptcha(id string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.captchas[id]; !ok {
		return ErrNotFound
	}
	delete(s.captchas, id)
	return nil
}
