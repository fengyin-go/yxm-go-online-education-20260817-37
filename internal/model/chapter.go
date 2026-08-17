package model

import (
	"strings"
	"time"
)

// Chapter 课程章节。
// Duration 表示视频时长（分钟）。
type Chapter struct {
	ID        string    `json:"id"`
	CourseID  string    `json:"course_id"`
	Title     string    `json:"title"`
	Order     int       `json:"order"`
	Duration  int       `json:"duration"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

func (ch *Chapter) Validate() error {
	ch.Title = strings.TrimSpace(ch.Title)
	if ch.CourseID == "" {
		return NewValidationError("course_id", "所属课程不能为空")
	}
	if ch.Title == "" {
		return NewValidationError("title", "章节标题不能为空")
	}
	if ch.Order < 1 {
		return NewValidationError("order", "章节顺序必须从 1 开始")
	}
	if ch.Duration < 0 {
		return NewValidationError("duration", "章节时长不能为负")
	}
	return nil
}
