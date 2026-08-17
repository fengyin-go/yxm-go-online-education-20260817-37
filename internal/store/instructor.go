package store

import (
	"edu/internal/model"
)

func (s *MemoryStore) CreateInstructor(i *model.Instructor) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	for _, exist := range s.instructors {
		if exist.Email == i.Email {
			return ErrConflict
		}
	}
	s.instructors[i.ID] = i
	return nil
}

func (s *MemoryStore) GetInstructor(id string) (*model.Instructor, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	i, ok := s.instructors[id]
	if !ok {
		return nil, ErrNotFound
	}
	return i, nil
}

func (s *MemoryStore) ListInstructors() []*model.Instructor {
	s.mu.RLock()
	defer s.mu.RUnlock()
	list := make([]*model.Instructor, 0, len(s.instructors))
	for _, i := range s.instructors {
		list = append(list, i)
	}
	return list
}

func (s *MemoryStore) UpdateInstructor(i *model.Instructor) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.instructors[i.ID]; !ok {
		return ErrNotFound
	}
	for _, exist := range s.instructors {
		if exist.ID != i.ID && exist.Email == i.Email {
			return ErrConflict
		}
	}
	s.instructors[i.ID] = i
	return nil
}

func (s *MemoryStore) DeleteInstructor(id string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.instructors[id]; !ok {
		return ErrNotFound
	}
	delete(s.instructors, id)
	return nil
}
