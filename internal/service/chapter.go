package service

import (
	"sort"
	"time"

	"edu/internal/model"
	"edu/pkg/idgen"
)

// AddChapter 向课程追加章节，自动分配顺序号。
func (s *Service) AddChapter(courseID string, input model.Chapter) (*model.Chapter, error) {
	if _, err := s.store.GetCourse(courseID); err != nil {
		return nil, err
	}
	existing := s.store.ListChaptersByCourse(courseID)
	maxOrder := 0
	for _, ch := range existing {
		if ch.Order > maxOrder {
			maxOrder = ch.Order
		}
	}
	input.CourseID = courseID
	if input.Order == 0 {
		input.Order = maxOrder + 1
	}
	if err := input.Validate(); err != nil {
		return nil, err
	}
	now := time.Now()
	ch := &model.Chapter{
		ID:        idgen.Hex(),
		CourseID:  courseID,
		Title:     input.Title,
		Order:     input.Order,
		Duration:  input.Duration,
		CreatedAt: now,
		UpdatedAt: now,
	}
	if err := s.store.CreateChapter(ch); err != nil {
		return nil, err
	}
	return ch, nil
}

func (s *Service) GetChapter(id string) (*model.Chapter, error) {
	return s.store.GetChapter(id)
}

func (s *Service) UpdateChapter(id string, input model.Chapter) (*model.Chapter, error) {
	existing, err := s.store.GetChapter(id)
	if err != nil {
		return nil, err
	}
	if input.Title != "" {
		existing.Title = input.Title
	}
	if input.Duration > 0 {
		existing.Duration = input.Duration
	}
	if input.Order > 0 {
		existing.Order = input.Order
	}
	if err := existing.Validate(); err != nil {
		return nil, err
	}
	existing.UpdatedAt = time.Now()
	if err := s.store.UpdateChapter(existing); err != nil {
		return nil, err
	}
	return existing, nil
}

func (s *Service) DeleteChapter(id string) error {
	return s.store.DeleteChapter(id)
}

// ListChapters 按课程返回章节列表。
func (s *Service) ListChapters(courseID string) ([]*model.Chapter, error) {
	if courseID == "" {
		all := s.store.ListChapters()
		sort.Slice(all, func(i, j int) bool { return all[i].Order < all[j].Order })
		return all, nil
	}
	return s.CourseChapters(courseID)
}
