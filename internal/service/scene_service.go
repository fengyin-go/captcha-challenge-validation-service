package service

import (
	"sort"
	"time"

	"captcha/internal/model"
	"captcha/pkg/idgen"
)

func (s *Service) CreateScene(sc model.Scene) (*model.Scene, error) {
	if err := sc.Validate(); err != nil {
		return nil, err
	}
	now := time.Now()
	sc.ID = idgen.Hex()
	sc.CreatedAt = now
	sc.UpdatedAt = now
	if err := s.store.CreateScene(&sc); err != nil {
		return nil, err
	}
	return &sc, nil
}

func (s *Service) GetScene(id string) (*model.Scene, error) {
	return s.store.GetScene(id)
}

// GetSceneByCode 按场景编码查询。
func (s *Service) GetSceneByCode(code string) (*model.Scene, error) {
	return s.store.GetSceneByCode(code)
}

func (s *Service) ListScenes(filter model.SceneFilter, page, size int) ([]*model.Scene, int, error) {
	all := s.store.ListScenes()
	matched := make([]*model.Scene, 0, len(all))
	for _, sc := range all {
		if filter.Match(sc) {
			matched = append(matched, sc)
		}
	}
	sort.Slice(matched, func(i, j int) bool {
		return matched[i].CreatedAt.After(matched[j].CreatedAt)
	})
	total := len(matched)
	start := (page - 1) * size
	if start >= total {
		return []*model.Scene{}, total, nil
	}
	end := start + size
	if end > total {
		end = total
	}
	return matched[start:end], total, nil
}

func (s *Service) UpdateScene(id string, sc model.Scene) (*model.Scene, error) {
	existing, err := s.store.GetScene(id)
	if err != nil {
		return nil, err
	}
	existing.Name = sc.Name
	existing.Description = sc.Description
	existing.TTLSeconds = sc.TTLSeconds
	existing.MaxAttempts = sc.MaxAttempts
	existing.CharSet = sc.CharSet
	existing.Length = sc.Length
	existing.Status = sc.Status
	if err := existing.Validate(); err != nil {
		return nil, err
	}
	existing.UpdatedAt = time.Now()
	if err := s.store.UpdateScene(existing); err != nil {
		return nil, err
	}
	return existing, nil
}

func (s *Service) DeleteScene(id string) error {
	return s.store.DeleteScene(id)
}
