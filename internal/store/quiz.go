package store

import (
	"edu/internal/model"
)

func (s *MemoryStore) CreateQuiz(q *model.Quiz) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	for _, exist := range s.quizzes {
		if exist.Title == q.Title {
			return ErrConflict
		}
	}
	s.quizzes[q.ID] = q.Clone()
	return nil
}

func (s *MemoryStore) GetQuiz(id string) (*model.Quiz, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	q, ok := s.quizzes[id]
	if !ok {
		return nil, ErrNotFound
	}
	return q.Clone(), nil
}

func (s *MemoryStore) ListQuizzes() []*model.Quiz {
	s.mu.RLock()
	defer s.mu.RUnlock()
	list := make([]*model.Quiz, 0, len(s.quizzes))
	for _, q := range s.quizzes {
		list = append(list, q.Clone())
	}
	return list
}

func (s *MemoryStore) ListQuizzesByCourse(courseID string) []*model.Quiz {
	s.mu.RLock()
	defer s.mu.RUnlock()
	list := make([]*model.Quiz, 0)
	for _, q := range s.quizzes {
		if q.CourseID == courseID {
			list = append(list, q.Clone())
		}
	}
	return list
}

func (s *MemoryStore) DeleteQuiz(id string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.quizzes[id]; !ok {
		return ErrNotFound
	}
	delete(s.quizzes, id)
	return nil
}
