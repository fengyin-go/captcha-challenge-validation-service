package store

import "captcha/internal/model"

func (s *MemoryStore) CreateVerification(v *model.VerificationRecord) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.verifications[v.ID] = v
	return nil
}

func (s *MemoryStore) GetVerification(id string) (*model.VerificationRecord, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	v, ok := s.verifications[id]
	if !ok {
		return nil, ErrNotFound
	}
	return v, nil
}

func (s *MemoryStore) ListVerifications() []*model.VerificationRecord {
	s.mu.RLock()
	defer s.mu.RUnlock()
	list := make([]*model.VerificationRecord, 0, len(s.verifications))
	for _, v := range s.verifications {
		list = append(list, v)
	}
	return list
}
