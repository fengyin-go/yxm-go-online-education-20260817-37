package service

import (
	"sort"
	"time"

	"edu/internal/model"
	"edu/pkg/idgen"
)

func (s *Service) CreateInstructor(input model.Instructor) (*model.Instructor, error) {
	if err := input.Validate(); err != nil {
		return nil, err
	}
	now := time.Now()
	i := &model.Instructor{
		ID:        idgen.Hex(),
		Name:      input.Name,
		Email:     input.Email,
		Bio:       input.Bio,
		Specialty: input.Specialty,
		CreatedAt: now,
		UpdatedAt: now,
	}
	if err := s.store.CreateInstructor(i); err != nil {
		return nil, err
	}
	return i, nil
}

func (s *Service) GetInstructor(id string) (*model.Instructor, error) {
	return s.store.GetInstructor(id)
}

func (s *Service) ListInstructors(filter model.InstructorFilter, page, size int) ([]*model.Instructor, int, error) {
	all := s.store.ListInstructors()
	matched := make([]*model.Instructor, 0, len(all))
	for _, i := range all {
		if filter.Match(i) {
			matched = append(matched, i)
		}
	}
	sort.Slice(matched, func(i, j int) bool { return matched[i].CreatedAt.After(matched[j].CreatedAt) })
	total := len(matched)
	start := (page - 1) * size
	if start >= total {
		return []*model.Instructor{}, total, nil
	}
	end := start + size
	if end > total {
		end = total
	}
	return matched[start:end], total, nil
}

func (s *Service) UpdateInstructor(id string, input model.Instructor) (*model.Instructor, error) {
	existing, err := s.store.GetInstructor(id)
	if err != nil {
		return nil, err
	}
	if input.Name != "" {
		existing.Name = input.Name
	}
	if input.Email != "" {
		existing.Email = input.Email
	}
	if input.Bio != "" {
		existing.Bio = input.Bio
	}
	if input.Specialty != "" {
		existing.Specialty = input.Specialty
	}
	if err := existing.Validate(); err != nil {
		return nil, err
	}
	existing.UpdatedAt = time.Now()
	if err := s.store.UpdateInstructor(existing); err != nil {
		return nil, err
	}
	return existing, nil
}

func (s *Service) DeleteInstructor(id string) error {
	// 跨实体校验：讲师仍有已发布课程时不允许删除
	for _, c := range s.store.ListCourses() {
		if c.InstructorID == id && c.Status != model.CourseOffline {
			return model.NewValidationError("instructor", "该讲师仍有课程，无法删除")
		}
	}
	return s.store.DeleteInstructor(id)
}
