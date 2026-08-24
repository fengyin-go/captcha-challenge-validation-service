package store

import "captcha/internal/model"

func (s *MemoryStore) CreateScene(sc *model.Scene) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	for _, exist := range s.scenes {
		if exist.Code == sc.Code {
			return ErrConflict
		}
	}
	s.scenes[sc.ID] = sc
	return nil
}

func (s *MemoryStore) GetScene(id string) (*model.Scene, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	sc, ok := s.scenes[id]
	if !ok {
		return nil, ErrNotFound
	}
	return sc, nil
}

func (s *MemoryStore) GetSceneByCode(code string) (*model.Scene, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	for _, sc := range s.scenes {
		if sc.Code == code {
			return sc, nil
		}
	}
	return nil, ErrNotFound
}

func (s *MemoryStore) ListScenes() []*model.Scene {
	s.mu.RLock()
	defer s.mu.RUnlock()
	list := make([]*model.Scene, 0, len(s.scenes))
	for _, sc := range s.scenes {
		list = append(list, sc)
	}
	return list
}

func (s *MemoryStore) UpdateScene(sc *model.Scene) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.scenes[sc.ID]; !ok {
		return ErrNotFound
	}
	for _, exist := range s.scenes {
		if exist.ID != sc.ID && exist.Code == sc.Code {
			return ErrConflict
		}
	}
	s.scenes[sc.ID] = sc
	return nil
}

func (s *MemoryStore) DeleteScene(id string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.scenes[id]; !ok {
		return ErrNotFound
	}
	delete(s.scenes, id)
	return nil
}
