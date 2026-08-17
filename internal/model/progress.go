package model

import (
	"strings"
	"time"
)

const (
	ProgressLearning  = "learning"
	ProgressCompleted = "completed"
)

func StatusForPercent(percent int) string {
	if percent >= 100 {
		return ProgressCompleted
	}
	return ProgressLearning
}

// Progress 学习进度记录，一个报名对应多个章节进度。
type Progress struct {
	ID           string     `json:"id"`
	EnrollmentID string     `json:"enrollment_id"`
	ChapterID    string     `json:"chapter_id"`
	UserID       string     `json:"user_id"`
	Percent      int        `json:"percent"`
	Status       string     `json:"status"`
	StartedAt    time.Time  `json:"started_at"`
	FinishedAt   *time.Time `json:"finished_at,omitempty"`
	UpdatedAt    time.Time  `json:"updated_at"`
}

func (p *Progress) Validate() error {
	p.UserID = strings.TrimSpace(p.UserID)
	if p.EnrollmentID == "" {
		return NewValidationError("enrollment_id", "报名记录不能为空")
	}
	if p.ChapterID == "" {
		return NewValidationError("chapter_id", "章节不能为空")
	}
	if p.UserID == "" {
		return NewValidationError("user_id", "用户不能为空")
	}
	if p.Percent < 0 || p.Percent > 100 {
		return NewValidationError("percent", "进度百分比必须在 0-100 之间")
	}
	if p.Status == "" {
		p.Status = ProgressLearning
	}
	if p.Status != ProgressLearning && p.Status != ProgressCompleted {
		return NewValidationError("status", "进度状态不合法")
	}
	return nil
}

type ProgressFilter struct {
	UserID       string
	EnrollmentID string
	ChapterID    string
	Status       string
}

func (f ProgressFilter) Match(p *Progress) bool {
	if f.UserID != "" && p.UserID != f.UserID {
		return false
	}
	if f.EnrollmentID != "" && p.EnrollmentID != f.EnrollmentID {
		return false
	}
	if f.ChapterID != "" && p.ChapterID != f.ChapterID {
		return false
	}
	if f.Status != "" && p.Status != f.Status {
		return false
	}
	return true
}
