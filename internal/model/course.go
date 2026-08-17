package model

import (
	"strings"
	"time"
)

const (
	CourseDraft     = "draft"
	CoursePublished = "published"
	CourseOffline   = "offline"
)

const (
	LevelBeginner     = "beginner"
	LevelIntermediate = "intermediate"
	LevelAdvanced     = "advanced"
)

// courseTransitions 课程状态机：草稿可发布或下架，已发布可下架，已下架可重新发布。
var courseTransitions = map[string]map[string]bool{
	CourseDraft:     {CoursePublished: true, CourseOffline: true},
	CoursePublished: {CourseOffline: true},
	CourseOffline:   {CoursePublished: true},
}

// CanTransitionCourse 判断课程状态流转是否合法。
func CanTransitionCourse(from, to string) bool {
	if m, ok := courseTransitions[from]; ok {
		return m[to]
	}
	return false
}

// Course 课程。
// Price 使用 int64「分」表示，避免浮点精度问题。
type Course struct {
	ID           string     `json:"id"`
	Title        string     `json:"title"`
	Description  string     `json:"description"`
	CategoryID   string     `json:"category_id"`
	InstructorID string     `json:"instructor_id"`
	Price        int64      `json:"price"`
	Level        string     `json:"level"`
	Status       string     `json:"status"`
	StudentCount int        `json:"student_count"`
	CreatedAt    time.Time  `json:"created_at"`
	UpdatedAt    time.Time  `json:"updated_at"`
	PublishedAt  *time.Time `json:"published_at,omitempty"`
}

func (c *Course) Validate() error {
	c.Title = strings.TrimSpace(c.Title)
	c.Description = strings.TrimSpace(c.Description)
	if c.Title == "" {
		return NewValidationError("title", "课程标题不能为空")
	}
	if c.CategoryID == "" {
		return NewValidationError("category_id", "所属分类不能为空")
	}
	if c.InstructorID == "" {
		return NewValidationError("instructor_id", "授课讲师不能为空")
	}
	if c.Price < 0 {
		return NewValidationError("price", "价格不能为负")
	}
	if c.Level == "" {
		c.Level = LevelBeginner
	}
	if c.Level != LevelBeginner && c.Level != LevelIntermediate && c.Level != LevelAdvanced {
		return NewValidationError("level", "课程难度不合法")
	}
	if c.Status == "" {
		c.Status = CourseDraft
	}
	if c.Status != CourseDraft && c.Status != CoursePublished && c.Status != CourseOffline {
		return NewValidationError("status", "课程状态不合法")
	}
	return nil
}

type CourseFilter struct {
	CategoryID string
	Level      string
	Status     string
	MinPrice   *int64
	MaxPrice   *int64
	Keyword    string
}

func (f CourseFilter) Match(c *Course) bool {
	if f.CategoryID != "" && c.CategoryID != f.CategoryID {
		return false
	}
	if f.Level != "" && c.Level != f.Level {
		return false
	}
	if f.Status != "" && c.Status != f.Status {
		return false
	}
	if f.MinPrice != nil && c.Price < *f.MinPrice {
		return false
	}
	if f.MaxPrice != nil && c.Price > *f.MaxPrice {
		return false
	}
	if f.Keyword != "" {
		k := strings.ToLower(strings.TrimSpace(f.Keyword))
		if k != "" && !strings.Contains(strings.ToLower(c.Title), k) {
			return false
		}
	}
	return true
}
