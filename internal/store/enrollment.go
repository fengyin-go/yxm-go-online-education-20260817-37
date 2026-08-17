package store

import (
	"edu/internal/model"
)

func (s *MemoryStore) CreateEnrollment(e *model.Enrollment) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	for _, exist := range s.enrollments {
		if exist.CourseID == e.CourseID && exist.UserID == e.UserID &&
			exist.Status != model.EnrollmentCanceled {
			return ErrConflict
		}
	}
	s.enrollments[e.ID] = e
	return nil
}

func (s *MemoryStore) GetEnrollment(id string) (*model.Enrollment, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	e, ok := s.enrollments[id]
	if !ok {
		return nil, ErrNotFound
	}
	return e, nil
}

func (s *MemoryStore) ListEnrollments() []*model.Enrollment {
	s.mu.RLock()
	defer s.mu.RUnlock()
	list := make([]*model.Enrollment, 0, len(s.enrollments))
	for _, e := range s.enrollments {
		list = append(list, e)
	}
	return list
}

func (s *MemoryStore) ListEnrollmentsByUserCourse(userID, courseID string) []*model.Enrollment {
	s.mu.RLock()
	defer s.mu.RUnlock()
	list := make([]*model.Enrollment, 0)
	for _, e := range s.enrollments {
		if e.UserID == userID && e.CourseID == courseID {
			list = append(list, e)
		}
	}
	return list
}

func (s *MemoryStore) UpdateEnrollment(e *model.Enrollment) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.enrollments[e.ID]; !ok {
		return ErrNotFound
	}
	s.enrollments[e.ID] = e
	return nil
}

func (s *MemoryStore) DeleteEnrollment(id string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.enrollments[id]; !ok {
		return ErrNotFound
	}
	delete(s.enrollments, id)
	return nil
}
