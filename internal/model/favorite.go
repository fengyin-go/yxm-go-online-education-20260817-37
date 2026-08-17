package model

import (
	"strings"
	"time"
)

// Favorite 课程收藏。
type Favorite struct {
	ID        string    `json:"id"`
	UserID    string    `json:"user_id"`
	CourseID  string    `json:"course_id"`
	CreatedAt time.Time `json:"created_at"`
}

func (f *Favorite) Validate() error {
	f.Normalize()
	if f.UserID == "" {
		return NewValidationError("user_id", "用户不能为空")
	}
	if f.CourseID == "" {
		return NewValidationError("course_id", "课程不能为空")
	}
	return nil
}

func (f *Favorite) Normalize() {
	f.UserID = strings.TrimSpace(f.UserID)
	f.CourseID = strings.TrimSpace(f.CourseID)
}

type FavoriteFilter struct {
	UserID   string
	CourseID string
}

func (f FavoriteFilter) Match(fav *Favorite) bool {
	if f.UserID != "" && fav.UserID != f.UserID {
		return false
	}
	if f.CourseID != "" && fav.CourseID != f.CourseID {
		return false
	}
	return true
}
