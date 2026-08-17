package service

import (
	"sort"
	"time"

	"edu/internal/model"
	"edu/internal/store"
	"edu/pkg/idgen"
)

// StartProgress 开始学习某章节：创建一条学习进度记录。
func (s *Service) StartProgress(enrollmentID, chapterID, userID string) (*model.Progress, error) {
	e, err := s.store.GetEnrollment(enrollmentID)
	if err != nil {
		return nil, err
	}
	if e.Status != model.EnrollmentEnrolled {
		return nil, model.NewValidationError("enrollment", "报名未确认，无法开始学习")
	}
	if userID != "" && e.UserID != userID {
		return nil, model.NewValidationError("user_id", "用户与报名记录不匹配")
	}
	ch, err := s.store.GetChapter(chapterID)
	if err != nil {
		return nil, err
	}
	if ch.CourseID != e.CourseID {
		return nil, model.NewValidationError("chapter", "章节不属于该课程")
	}
	now := time.Now()
	p := &model.Progress{
		ID:           idgen.Hex(),
		EnrollmentID: enrollmentID,
		ChapterID:    chapterID,
		UserID:       e.UserID,
		Percent:      0,
		Status:       model.ProgressLearning,
		StartedAt:    now,
		UpdatedAt:    now,
	}
	if err := s.store.CreateProgress(p); err != nil {
		return nil, err
	}
	return p, nil
}

// UpdateProgress 更新学习进度；达到 100% 时标记完成。
func (s *Service) UpdateProgress(id string, percent int) (*model.Progress, error) {
	p, err := s.store.GetProgress(id)
	if err != nil {
		return nil, err
	}
	if p.Status == model.ProgressCompleted {
		return nil, store.ErrConflict
	}
	if percent < 0 || percent > 100 {
		return nil, model.NewValidationError("percent", "进度百分比必须在 0-100 之间")
	}
	p.Percent = percent
	p.Status = model.StatusForPercent(percent)
	if p.Status == model.ProgressCompleted {
		now := time.Now()
		p.FinishedAt = &now
	}
	p.UpdatedAt = time.Now()
	if err := s.store.UpdateProgress(p); err != nil {
		return nil, err
	}
	// 若该报名下所有章节均完成，则自动完成报名
	if percent >= 100 {
		s.maybeCompleteEnrollment(p.EnrollmentID)
	}
	return p, nil
}

// maybeCompleteEnrollment 检查报名下所有章节是否均已学完，是则完成报名。
func (s *Service) maybeCompleteEnrollment(enrollmentID string) {
	e, err := s.store.GetEnrollment(enrollmentID)
	if err != nil || e.Status != model.EnrollmentEnrolled {
		return
	}
	chapters := s.store.ListChaptersByCourse(e.CourseID)
	if len(chapters) == 0 {
		return
	}
	completed := 0
	for _, ch := range chapters {
		for _, p := range s.store.ListProgress() {
			if p.EnrollmentID == enrollmentID && p.ChapterID == ch.ID && p.Status == model.ProgressCompleted {
				completed++
				break
			}
		}
	}
	if completed >= len(chapters) {
		now := time.Now()
		e.Status = model.EnrollmentCompleted
		e.CompletedAt = &now
		_ = s.store.UpdateEnrollment(e)
		s.issueCertificate(enrollmentID)
	}
}

func (s *Service) GetProgress(id string) (*model.Progress, error) {
	return s.store.GetProgress(id)
}

func (s *Service) ListProgress(filter model.ProgressFilter, page, size int) ([]*model.Progress, int, error) {
	all := s.store.ListProgress()
	matched := make([]*model.Progress, 0, len(all))
	for _, p := range all {
		if filter.Match(p) {
			matched = append(matched, p)
		}
	}
	sort.Slice(matched, func(i, j int) bool { return matched[i].UpdatedAt.After(matched[j].UpdatedAt) })
	total := len(matched)
	start := (page - 1) * size
	if start >= total {
		return []*model.Progress{}, total, nil
	}
	end := start + size
	if end > total {
		end = total
	}
	return matched[start:end], total, nil
}

// EnrollmentProgress 返回某报名下所有章节的完成情况。
func (s *Service) EnrollmentProgress(enrollmentID string) ([]*model.Progress, error) {
	if _, err := s.store.GetEnrollment(enrollmentID); err != nil {
		return nil, err
	}
	result := make([]*model.Progress, 0)
	for _, p := range s.store.ListProgress() {
		if p.EnrollmentID == enrollmentID {
			result = append(result, p)
		}
	}
	sort.Slice(result, func(i, j int) bool { return result[i].StartedAt.Before(result[j].StartedAt) })
	return result, nil
}
