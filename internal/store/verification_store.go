package store

import "captcha/internal/model"

func (s *MemoryStore) CreateVerification(v *model.VerificationRecord) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.verifications[v.ID] = v
	return nil
}

// CreateVerificationIfAbsent 幂等地写入校验记录：若 v.ID 已存在则保留既有记录
// 并返回它（first-write-wins），否则插入。
//
// 用于校验记录重试落库场景——第一次写入已成功但回执超时，重试复用同一稳定
// 幂等键（即 v.ID）再次调用时不会产生重复记录，库里始终只保留第一次写入
// 的那一条。
func (s *MemoryStore) CreateVerificationIfAbsent(v *model.VerificationRecord) (*model.VerificationRecord, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if existing, ok := s.verifications[v.ID]; ok {
		return existing, nil
	}
	s.verifications[v.ID] = v
	return v, nil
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
