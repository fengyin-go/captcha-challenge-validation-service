package service

import (
	"sort"

	"captcha/internal/model"
)

func (s *Service) GetVerification(id string) (*model.VerificationRecord, error) {
	return s.store.GetVerification(id)
}

func (s *Service) ListVerifications(filter model.VerificationFilter, page, size int) ([]*model.VerificationRecord, int, error) {
	all := s.store.ListVerifications()
	matched := make([]*model.VerificationRecord, 0, len(all))
	for _, v := range all {
		if filter.Match(v) {
			matched = append(matched, v)
		}
	}
	sort.Slice(matched, func(i, j int) bool {
		return matched[i].At.After(matched[j].At)
	})
	total := len(matched)
	start := (page - 1) * size
	if start >= total {
		return []*model.VerificationRecord{}, total, nil
	}
	end := start + size
	if end > total {
		end = total
	}
	return matched[start:end], total, nil
}
