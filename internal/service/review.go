package service

import (
	"sort"
	"time"

	"edu/internal/model"
	"edu/pkg/idgen"
)

// CreateReview 提交课程评价：要求用户已完成或正在学习该课程。
func (s *Service) CreateReview(input model.Review) (*model.Review, error) {
	if err := input.Validate(); err != nil {
		return nil, err
	}
	if _, err := s.store.GetCourse(input.CourseID); err != nil {
		return nil, err
	}
	// 跨实体校验：评价者须有该课程的有效报名
	hasEnrollment := false
	for _, e := range s.store.ListEnrollments() {
		if e.CourseID == input.CourseID && e.UserID == input.UserID && e.Status != model.EnrollmentCanceled {
			hasEnrollment = true
			break
		}
	}
	if !hasEnrollment {
		return nil, model.NewValidationError("user_id", "用户未报名该课程，无法评价")
	}
	r := &model.Review{
		ID:        idgen.Hex(),
		CourseID:  input.CourseID,
		UserID:    input.UserID,
		Rating:    input.Rating,
		Content:   input.Content,
		CreatedAt: time.Now(),
	}
	if err := s.store.CreateReview(r); err != nil {
		return nil, err
	}
	return r, nil
}

func (s *Service) GetReview(id string) (*model.Review, error) {
	return s.store.GetReview(id)
}

func (s *Service) ListReviews(filter model.ReviewFilter, page, size int) ([]*model.Review, int, error) {
	all := s.store.ListReviews()
	matched := make([]*model.Review, 0, len(all))
	for _, r := range all {
		if filter.Match(r) {
			matched = append(matched, r)
		}
	}
	sort.Slice(matched, func(i, j int) bool { return matched[i].CreatedAt.After(matched[j].CreatedAt) })
	total := len(matched)
	start := (page - 1) * size
	if start >= total {
		return []*model.Review{}, total, nil
	}
	end := start + size
	if end > total {
		end = total
	}
	return matched[start:end], total, nil
}

func (s *Service) DeleteReview(id string) error {
	return s.store.DeleteReview(id)
}

// CourseRating 计算课程的平均评分。
func (s *Service) CourseRating(courseID string) (float64, int, error) {
	var sum int
	var count int
	for _, r := range s.store.ListReviews() {
		if r.CourseID == courseID {
			sum += r.Rating
			count++
		}
	}
	if count == 0 {
		return 0, 0, nil
	}
	return float64(sum) / float64(count), count, nil
}
