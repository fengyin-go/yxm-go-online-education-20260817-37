package service

import (
	"sort"
	"time"

	"edu/internal/model"
	"edu/pkg/idgen"
)

// issueCertificate 内部方法：为已完成的报名颁发证书。
func (s *Service) issueCertificate(enrollmentID string) {
	e, err := s.store.GetEnrollment(enrollmentID)
	if err != nil || e.Status != model.EnrollmentCompleted {
		return
	}
	// 已颁发则不重复
	for _, c := range s.store.ListCertificates() {
		if c.EnrollmentID == enrollmentID {
			return
		}
	}
	cert := &model.Certificate{
		ID:           idgen.Hex(),
		EnrollmentID: e.ID,
		CourseID:     e.CourseID,
		UserID:       e.UserID,
		Code:         "CERT-" + idgen.HexN(6),
		IssuedAt:     time.Now(),
	}
	if err := s.store.CreateCertificate(cert); err != nil {
		s.log.Warnf("颁发证书失败: %v", err)
	}
}

func (s *Service) GetCertificate(id string) (*model.Certificate, error) {
	return s.store.GetCertificate(id)
}

func (s *Service) ListCertificates(filter model.CertificateFilter, page, size int) ([]*model.Certificate, int, error) {
	all := s.store.ListCertificates()
	matched := make([]*model.Certificate, 0, len(all))
	for _, c := range all {
		if filter.Match(c) {
			matched = append(matched, c)
		}
	}
	sort.Slice(matched, func(i, j int) bool { return matched[i].IssuedAt.After(matched[j].IssuedAt) })
	total := len(matched)
	start := (page - 1) * size
	if start >= total {
		return []*model.Certificate{}, total, nil
	}
	end := start + size
	if end > total {
		end = total
	}
	return matched[start:end], total, nil
}
