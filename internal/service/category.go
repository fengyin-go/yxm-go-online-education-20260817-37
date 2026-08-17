package service

import (
	"sort"
	"time"

	"edu/internal/model"
	"edu/pkg/idgen"
)

func (s *Service) CreateCategory(input model.Category) (*model.Category, error) {
	if err := input.Validate(); err != nil {
		return nil, err
	}
	c := &model.Category{
		ID:          idgen.Hex(),
		Name:        input.Name,
		Description: input.Description,
		CreatedAt:   time.Now(),
	}
	if err := s.store.CreateCategory(c); err != nil {
		return nil, err
	}
	return c, nil
}

func (s *Service) GetCategory(id string) (*model.Category, error) {
	return s.store.GetCategory(id)
}

func (s *Service) ListCategories(page, size int) ([]*model.Category, int, error) {
	all := s.store.ListCategories()
	sort.Slice(all, func(i, j int) bool { return all[i].CreatedAt.After(all[j].CreatedAt) })
	total := len(all)
	start := (page - 1) * size
	if start >= total {
		return []*model.Category{}, total, nil
	}
	end := start + size
	if end > total {
		end = total
	}
	return all[start:end], total, nil
}

func (s *Service) UpdateCategory(id string, input model.Category) (*model.Category, error) {
	existing, err := s.store.GetCategory(id)
	if err != nil {
		return nil, err
	}
	if input.Name != "" {
		existing.Name = input.Name
	}
	if input.Description != "" {
		existing.Description = input.Description
	}
	if err := existing.Validate(); err != nil {
		return nil, err
	}
	if err := s.store.UpdateCategory(existing); err != nil {
		return nil, err
	}
	return existing, nil
}

func (s *Service) DeleteCategory(id string) error {
	// 跨实体校验：分类下仍有课程时不允许删除
	for _, c := range s.store.ListCourses() {
		if c.CategoryID == id {
			return model.NewValidationError("category", "该分类下仍有课程，无法删除")
		}
	}
	return s.store.DeleteCategory(id)
}
