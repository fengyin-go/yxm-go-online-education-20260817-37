package store

import (
	"edu/internal/model"
)

func (s *MemoryStore) CreateProgress(p *model.Progress) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	for _, exist := range s.progresses {
		if exist.EnrollmentID == p.EnrollmentID && exist.ChapterID == p.ChapterID {
			return ErrConflict
		}
	}
	s.progresses[p.ID] = p
	return nil
}

func (s *MemoryStore) GetProgress(id string) (*model.Progress, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	p, ok := s.progresses[id]
	if !ok {
		return nil, ErrNotFound
	}
	return p, nil
}

func (s *MemoryStore) ListProgress() []*model.Progress {
	s.mu.RLock()
	defer s.mu.RUnlock()
	list := make([]*model.Progress, 0, len(s.progresses))
	for _, p := range s.progresses {
		list = append(list, p)
	}
	return list
}

func (s *MemoryStore) UpdateProgress(p *model.Progress) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.progresses[p.ID]; !ok {
		return ErrNotFound
	}
	if p.Percent >= 100 {
		p.Status = model.ProgressCompleted
	}
	s.progresses[p.ID] = p
	return nil
}

func (s *MemoryStore) DeleteProgress(id string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.progresses[id]; !ok {
		return ErrNotFound
	}
	delete(s.progresses, id)
	return nil
}
