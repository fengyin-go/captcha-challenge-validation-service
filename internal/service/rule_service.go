package service

import (
	"sort"
	"time"

	"captcha/internal/model"
	"captcha/pkg/idgen"
)

func (s *Service) CreateRule(r model.Rule) (*model.Rule, error) {
	if err := r.Validate(); err != nil {
		return nil, err
	}
	// 校验场景存在
	if _, err := s.store.GetSceneByCode(r.SceneCode); err != nil {
		return nil, model.NewValidationError("scene_code", "场景不存在")
	}
	now := time.Now()
	r.ID = idgen.Hex()
	r.CreatedAt = now
	r.UpdatedAt = now
	if err := s.store.CreateRule(&r); err != nil {
		return nil, err
	}
	return &r, nil
}

func (s *Service) GetRule(id string) (*model.Rule, error) {
	return s.store.GetRule(id)
}

func (s *Service) ListRules(filter model.RuleFilter, page, size int) ([]*model.Rule, int, error) {
	all := s.store.ListRules()
	matched := make([]*model.Rule, 0, len(all))
	for _, r := range all {
		if filter.Match(r) {
			matched = append(matched, r)
		}
	}
	sort.Slice(matched, func(i, j int) bool {
		return matched[i].CreatedAt.After(matched[j].CreatedAt)
	})
	total := len(matched)
	start := (page - 1) * size
	if start >= total {
		return []*model.Rule{}, total, nil
	}
	end := start + size
	if end > total {
		end = total
	}
	return matched[start:end], total, nil
}

func (s *Service) UpdateRule(id string, r model.Rule) (*model.Rule, error) {
	existing, err := s.store.GetRule(id)
	if err != nil {
		return nil, err
	}
	existing.SceneCode = r.SceneCode
	existing.Length = r.Length
	existing.ExpireSeconds = r.ExpireSeconds
	existing.CharSet = r.CharSet
	existing.CaseSensitive = r.CaseSensitive
	if err := existing.Validate(); err != nil {
		return nil, err
	}
	existing.UpdatedAt = time.Now()
	if err := s.store.UpdateRule(existing); err != nil {
		return nil, err
	}
	return existing, nil
}

func (s *Service) DeleteRule(id string) error {
	return s.store.DeleteRule(id)
}
