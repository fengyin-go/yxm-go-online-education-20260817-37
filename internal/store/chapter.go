package store

import (
	"edu/internal/model"
)

func (s *MemoryStore) CreateChapter(ch *model.Chapter) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	for _, exist := range s.chapters {
		if exist.CourseID == ch.CourseID && exist.Order == ch.Order {
			return ErrConflict
		}
	}
	s.chapters[ch.ID] = ch
	return nil
}

func (s *MemoryStore) GetChapter(id string) (*model.Chapter, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	ch, ok := s.chapters[id]
	if !ok {
		return nil, ErrNotFound
	}
	return ch, nil
}

func (s *MemoryStore) ListChapters() []*model.Chapter {
	s.mu.RLock()
	defer s.mu.RUnlock()
	list := make([]*model.Chapter, 0, len(s.chapters))
	for _, ch := range s.chapters {
		list = append(list, ch)
	}
	return list
}

func (s *MemoryStore) ListChaptersByCourse(courseID string) []*model.Chapter {
	s.mu.RLock()
	defer s.mu.RUnlock()
	list := make([]*model.Chapter, 0)
	for _, ch := range s.chapters {
		if ch.CourseID == courseID {
			list = append(list, ch)
		}
	}
	return list
}

func (s *MemoryStore) UpdateChapter(ch *model.Chapter) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.chapters[ch.ID]; !ok {
		return ErrNotFound
	}
	for _, exist := range s.chapters {
		if exist.ID != ch.ID && exist.CourseID == ch.CourseID && exist.Order == ch.Order {
			return ErrConflict
		}
	}
	s.chapters[ch.ID] = ch
	return nil
}

func (s *MemoryStore) DeleteChapter(id string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.chapters[id]; !ok {
		return ErrNotFound
	}
	delete(s.chapters, id)
	return nil
}
