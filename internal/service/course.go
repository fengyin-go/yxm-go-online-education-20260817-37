package service

import (
	"fmt"
	"sort"
	"time"

	"edu/internal/model"
	"edu/internal/store"
	"edu/pkg/idgen"
)

func (s *Service) CreateCourse(input model.Course) (*model.Course, error) {
	if err := input.Validate(); err != nil {
		return nil, err
	}
	// 跨实体校验：分类与讲师必须存在
	if _, err := s.store.GetCategory(input.CategoryID); err != nil {
		return nil, err
	}
	if _, err := s.store.GetInstructor(input.InstructorID); err != nil {
		return nil, err
	}
	now := time.Now()
	c := &model.Course{
		ID:           idgen.Hex(),
		Title:        input.Title,
		Description:  input.Description,
		CategoryID:   input.CategoryID,
		InstructorID: input.InstructorID,
		Price:        input.Price,
		Level:        input.Level,
		Status:       model.CourseDraft,
		CreatedAt:    now,
		UpdatedAt:    now,
	}
	if err := s.store.CreateCourse(c); err != nil {
		return nil, err
	}
	return c, nil
}

func (s *Service) GetCourse(id string) (*model.Course, error) {
	c, err := s.store.GetCourse(id)
	if err != nil {
		return nil, fmt.Errorf("load course failed: %w", err)
	}
	return c, nil
}

func (s *Service) ListCourses(filter model.CourseFilter, page, size int) ([]*model.Course, int, error) {
	all := s.store.ListCourses()
	matched := make([]*model.Course, 0, len(all))
	for _, c := range all {
		if filter.Match(c) {
			matched = append(matched, c)
		}
	}
	sort.Slice(matched, func(i, j int) bool { return matched[i].CreatedAt.After(matched[j].CreatedAt) })
	total := len(matched)
	start := (page - 1) * size
	if start >= total {
		return []*model.Course{}, total, nil
	}
	end := start + size
	if end > total {
		end = total
	}
	return matched[start:end], total, nil
}

func (s *Service) UpdateCourse(id string, input model.Course) (*model.Course, error) {
	existing, err := s.store.GetCourse(id)
	if err != nil {
		return nil, err
	}
	if input.Title != "" {
		existing.Title = input.Title
	}
	if input.Description != "" {
		existing.Description = input.Description
	}
	if input.CategoryID != "" {
		if _, err := s.store.GetCategory(input.CategoryID); err != nil {
			return nil, err
		}
		existing.CategoryID = input.CategoryID
	}
	if input.InstructorID != "" {
		if _, err := s.store.GetInstructor(input.InstructorID); err != nil {
			return nil, err
		}
		existing.InstructorID = input.InstructorID
	}
	if input.Price >= 0 {
		existing.Price = input.Price
	}
	if input.Level != "" {
		existing.Level = input.Level
	}
	if err := existing.Validate(); err != nil {
		return nil, err
	}
	existing.UpdatedAt = time.Now()
	if err := s.store.UpdateCourse(existing); err != nil {
		return nil, err
	}
	return existing, nil
}

func (s *Service) DeleteCourse(id string) error {
	// 跨实体校验：存在进行中的报名时不允许删除
	for _, e := range s.store.ListEnrollments() {
		if e.CourseID == id && e.Status != model.EnrollmentCanceled {
			return model.NewValidationError("course", "该课程存在进行中的报名，无法删除")
		}
	}
	// 清理章节
	for _, ch := range s.store.ListChaptersByCourse(id) {
		_ = s.store.DeleteChapter(ch.ID)
	}
	return s.store.DeleteCourse(id)
}

// PublishCourse 发布课程：draft/offline -> published。
func (s *Service) PublishCourse(id string) (*model.Course, error) {
	c, err := s.store.GetCourse(id)
	if err != nil {
		return nil, err
	}
	if !model.CanTransitionCourse(c.Status, model.CoursePublished) {
		return nil, store.ErrConflict
	}
	// 发布前要求至少有一个章节
	if len(s.store.ListChaptersByCourse(id)) == 0 {
		return nil, model.NewValidationError("course", "课程至少需要一个章节才能发布")
	}
	now := time.Now()
	c.Status = model.CoursePublished
	c.PublishedAt = &now
	c.UpdatedAt = now
	if err := s.store.UpdateCourse(c); err != nil {
		return nil, err
	}
	return c, nil
}

// OfflineCourse 下架课程：published -> offline。
func (s *Service) OfflineCourse(id string) (*model.Course, error) {
	c, err := s.store.GetCourse(id)
	if err != nil {
		return nil, err
	}
	if !model.CanTransitionCourse(c.Status, model.CourseOffline) {
		return nil, store.ErrConflict
	}
	c.Status = model.CourseOffline
	c.UpdatedAt = time.Now()
	if err := s.store.UpdateCourse(c); err != nil {
		return nil, err
	}
	return c, nil
}

// CourseChapters 返回课程章节（按 Order 升序）。
func (s *Service) CourseChapters(courseID string) ([]*model.Chapter, error) {
	if _, err := s.store.GetCourse(courseID); err != nil {
		return nil, err
	}
	chapters := s.store.ListChaptersByCourse(courseID)
	sort.Slice(chapters, func(i, j int) bool { return chapters[i].Order < chapters[j].Order })
	return chapters, nil
}
