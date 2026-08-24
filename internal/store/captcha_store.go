package store

import "captcha/internal/model"

func (s *MemoryStore) CreateCaptcha(c *model.Captcha) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.captchas[c.ID] = c
	return nil
}

func (s *MemoryStore) GetCaptcha(id string) (*model.Captcha, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	c, ok := s.captchas[id]
	if !ok {
		return nil, ErrNotFound
	}
	return c, nil
}

func (s *MemoryStore) ListCaptchas() []*model.Captcha {
	s.mu.RLock()
	defer s.mu.RUnlock()
	list := make([]*model.Captcha, 0, len(s.captchas))
	for _, c := range s.captchas {
		list = append(list, c)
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
