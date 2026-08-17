package model

import (
	"strings"
	"time"
)

// Review 课程评价。
type Review struct {
	ID        string    `json:"id"`
	CourseID  string    `json:"course_id"`
	UserID    string    `json:"user_id"`
	Rating    int       `json:"rating"`
	Content   string    `json:"content"`
	CreatedAt time.Time `json:"created_at"`
}

func (r *Review) Validate() error {
	r.UserID = strings.TrimSpace(r.UserID)
	r.Content = strings.TrimSpace(r.Content)
	if r.CourseID == "" {
		return NewValidationError("course_id", "课程不能为空")
	}
	if r.UserID == "" {
		return NewValidationError("user_id", "用户不能为空")
	}
	if r.Rating < 1 || r.Rating > 5 {
		return NewValidationError("rating", "评分必须在 1-5 之间")
	}
	return nil
}

type ReviewFilter struct {
	CourseID string
	UserID   string
	Rating   int
}

func (f ReviewFilter) Match(r *Review) bool {
	if f.CourseID != "" && r.CourseID != f.CourseID {
		return false
	}
	if f.UserID != "" && r.UserID != f.UserID {
		return false
	}
	if f.Rating > 0 && r.Rating != f.Rating {
		return false
	}
	return true
}
