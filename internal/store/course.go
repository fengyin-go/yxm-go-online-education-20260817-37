package store

import (
	"fmt"

	"edu/internal/model"
)

func (s *MemoryStore) CreateCourse(c *model.Course) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	for _, exist := range s.courses {
		if exist.Title == c.Title {
			return ErrConflict
		}
	}
	s.courses[c.ID] = c
	return nil
}

func (s *MemoryStore) GetCourse(id string) (*model.Course, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	c, ok := s.courses[id]
	if !ok {
		return nil, fmt.Errorf("course lookup %q: %w", id, ErrNotFound)
	}
	return c, nil
}

func (s *MemoryStore) GetCourseByTitle(title string) (*model.Course, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	for _, c := range s.courses {
		if c.Title == title {
			return c, nil
		}
	}
	return nil, fmt.Errorf("course title %q: %w", title, ErrNotFound)
}

func (s *MemoryStore) ListCourses() []*model.Course {
	s.mu.RLock()
	defer s.mu.RUnlock()
	list := make([]*model.Course, 0, len(s.courses))
	for _, c := range s.courses {
		list = append(list, c)
	}
	return list
}

func (s *MemoryStore) UpdateCourse(c *model.Course) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.courses[c.ID]; !ok {
		return ErrNotFound
	}
	for _, exist := range s.courses {
		if exist.ID != c.ID && exist.Title == c.Title {
			return ErrConflict
		}
	}
	s.courses[c.ID] = c
	return nil
}

func (s *MemoryStore) DeleteCourse(id string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.courses[id]; !ok {
		return fmt.Errorf("course delete %q: %w", id, ErrNotFound)
	}
	delete(s.courses, id)
	return nil
}
