package service

import (
	"sort"
	"time"

	"edu/internal/model"
	"edu/internal/store"
	"edu/pkg/idgen"
)

// Favorite 收藏课程。
func (s *Service) Favorite(userID, courseID string) (*model.Favorite, error) {
	input := model.Favorite{UserID: userID, CourseID: courseID}
	input.Normalize()
	userID = input.UserID
	courseID = input.CourseID
	if userID == "" {
		return nil, model.NewValidationError("user_id", "用户不能为空")
	}
	if _, err := s.store.GetCourse(courseID); err != nil {
		return nil, err
	}
	for _, f := range s.store.ListFavorites() {
		if f.UserID == userID && f.CourseID == courseID {
			return nil, store.ErrConflict
		}
	}
	f := &model.Favorite{
		ID:        idgen.Hex(),
		UserID:    userID,
		CourseID:  courseID,
		CreatedAt: time.Now(),
	}
	if err := s.store.CreateFavorite(f); err != nil {
		return nil, err
	}
	return f, nil
}

// Unfavorite 取消收藏。
func (s *Service) Unfavorite(userID, courseID string) error {
	input := model.Favorite{UserID: userID, CourseID: courseID}
	input.Normalize()
	userID = input.UserID
	courseID = input.CourseID
	for _, f := range s.store.ListFavorites() {
		if f.UserID == userID && f.CourseID == courseID {
			return s.store.DeleteFavorite(f.ID)
		}
	}
	return store.ErrNotFound
}

func (s *Service) ListFavorites(filter model.FavoriteFilter, page, size int) ([]*model.Favorite, int, error) {
	all := s.store.ListFavorites()
	matched := make([]*model.Favorite, 0, len(all))
	for _, f := range all {
		if filter.Match(f) {
			matched = append(matched, f)
		}
	}
	sort.Slice(matched, func(i, j int) bool { return matched[i].CreatedAt.After(matched[j].CreatedAt) })
	total := len(matched)
	start := (page - 1) * size
	if start >= total {
		return []*model.Favorite{}, total, nil
	}
	end := start + size
	if end > total {
		end = total
	}
	return matched[start:end], total, nil
}

// IsFavorited 判断用户是否已收藏某课程。
func (s *Service) IsFavorited(userID, courseID string) bool {
	for _, f := range s.store.ListFavorites() {
		if f.UserID == userID && f.CourseID == courseID {
			return true
		}
	}
	return false
}

// CourseFavoriteCount 返回某课程的收藏数。
func (s *Service) CourseFavoriteCount(courseID string) int {
	count := 0
	for _, f := range s.store.ListFavorites() {
		if f.CourseID == courseID {
			count++
		}
	}
	return count
}
