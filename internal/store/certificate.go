package store

import (
	"edu/internal/model"
)

func (s *MemoryStore) CreateCertificate(c *model.Certificate) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	for _, exist := range s.certificates {
		if exist.EnrollmentID == c.EnrollmentID {
			return ErrConflict
		}
	}
	s.certificates[c.ID] = c
	return nil
}

func (s *MemoryStore) GetCertificate(id string) (*model.Certificate, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	c, ok := s.certificates[id]
	if !ok {
		return nil, ErrNotFound
	}
	return c, nil
}

func (s *MemoryStore) ListCertificates() []*model.Certificate {
	s.mu.RLock()
	defer s.mu.RUnlock()
	list := make([]*model.Certificate, 0, len(s.certificates))
	for _, c := range s.certificates {
		list = append(list, c)
	}
	return list
}
