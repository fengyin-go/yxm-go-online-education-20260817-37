package service

import (
	"sort"
	"time"

	"edu/internal/model"
	"edu/internal/store"
	"edu/pkg/idgen"
)

// Enroll 报名课程：创建一条 pending 状态的报名记录。
func (s *Service) Enroll(courseID, userID string) (*model.Enrollment, error) {
	if userID == "" {
		return nil, model.NewValidationError("user_id", "用户不能为空")
	}
	c, err := s.store.GetCourse(courseID)
	if err != nil {
		return nil, err
	}
	if c.Status != model.CoursePublished {
		return nil, model.NewValidationError("course", "课程未发布，无法报名")
	}
	// 唯一性：同一用户对同一课程只能有一条未取消的报名
	for _, e := range s.store.ListEnrollments() {
		if e.CourseID == courseID && e.UserID == userID && e.Status != model.EnrollmentCanceled {
			return nil, store.ErrConflict
		}
	}
	now := time.Now()
	e := &model.Enrollment{
		ID:        idgen.Hex(),
		CourseID:  courseID,
		UserID:    userID,
		Status:    model.EnrollmentPending,
		Amount:    c.Price,
		CreatedAt: now,
	}
	if err := s.store.CreateEnrollment(e); err != nil {
		return nil, err
	}
	return e, nil
}

// ConfirmEnrollment 确认报名：pending -> enrolled，并累加课程学生数。
func (s *Service) ConfirmEnrollment(id string) (*model.Enrollment, error) {
	e, err := s.store.GetEnrollment(id)
	if err != nil {
		return nil, err
	}
	if !model.CanTransitionEnrollment(e.Status, model.EnrollmentEnrolled) {
		return nil, store.ErrConflict
	}
	now := time.Now()
	e.Status = model.EnrollmentEnrolled
	e.EnrolledAt = &now
	if err := s.store.UpdateEnrollment(e); err != nil {
		return nil, err
	}
	if c, err := s.store.GetCourse(e.CourseID); err == nil {
		c.StudentCount++
		_ = s.store.UpdateCourse(c)
	}
	return e, nil
}

// CompleteEnrollment 完成课程：enrolled -> completed。
func (s *Service) CompleteEnrollment(id string) (*model.Enrollment, error) {
	e, err := s.store.GetEnrollment(id)
	if err != nil {
		return nil, err
	}
	if !model.CanTransitionEnrollment(e.Status, model.EnrollmentCompleted) {
		return nil, store.ErrConflict
	}
	now := time.Now()
	e.Status = model.EnrollmentCompleted
	e.CompletedAt = &now
	if err := s.store.UpdateEnrollment(e); err != nil {
		return nil, err
	}
	s.issueCertificate(id)
	return e, nil
}

// CancelEnrollment 取消报名：pending -> canceled。
func (s *Service) CancelEnrollment(id string) (*model.Enrollment, error) {
	e, err := s.store.GetEnrollment(id)
	if err != nil {
		return nil, err
	}
	if !model.CanTransitionEnrollment(e.Status, model.EnrollmentCanceled) {
		return nil, store.ErrConflict
	}
	e.Status = model.EnrollmentCanceled
	if err := s.store.UpdateEnrollment(e); err != nil {
		return nil, err
	}
	return e, nil
}

func (s *Service) GetEnrollment(id string) (*model.Enrollment, error) {
	return s.store.GetEnrollment(id)
}

func (s *Service) ListEnrollments(filter model.EnrollmentFilter, page, size int) ([]*model.Enrollment, int, error) {
	all := s.store.ListEnrollments()
	matched := make([]*model.Enrollment, 0, len(all))
	for _, e := range all {
		if filter.Match(e) {
			matched = append(matched, e)
		}
	}
	sort.Slice(matched, func(i, j int) bool { return matched[i].CreatedAt.After(matched[j].CreatedAt) })
	total := len(matched)
	start := (page - 1) * size
	if start >= total {
		return []*model.Enrollment{}, total, nil
	}
	end := start + size
	if end > total {
		end = total
	}
	return matched[start:end], total, nil
}
