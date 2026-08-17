package model

import (
	"strings"
	"time"
)

const (
	EnrollmentPending   = "pending"
	EnrollmentEnrolled  = "enrolled"
	EnrollmentCompleted = "completed"
	EnrollmentCanceled  = "canceled"
)

// enrollmentTransitions 报名状态机。
var enrollmentTransitions = map[string]map[string]bool{
	EnrollmentPending:  {EnrollmentEnrolled: true, EnrollmentCanceled: true},
	EnrollmentEnrolled: {EnrollmentCompleted: true},
}

// CanTransitionEnrollment 判断报名状态流转是否合法。
func CanTransitionEnrollment(from, to string) bool {
	if m, ok := enrollmentTransitions[from]; ok {
		return m[to]
	}
	return false
}

func CanReviewCourse(status string) bool {
	return status == EnrollmentEnrolled || status == EnrollmentCompleted
}

// Enrollment 课程报名记录。
// Amount 表示实付金额（分）。
type Enrollment struct {
	ID          string     `json:"id"`
	CourseID    string     `json:"course_id"`
	UserID      string     `json:"user_id"`
	Status      string     `json:"status"`
	Amount      int64      `json:"amount"`
	CreatedAt   time.Time  `json:"created_at"`
	EnrolledAt  *time.Time `json:"enrolled_at,omitempty"`
	CompletedAt *time.Time `json:"completed_at,omitempty"`
}

func (e *Enrollment) Validate() error {
	e.UserID = strings.TrimSpace(e.UserID)
	if e.CourseID == "" {
		return NewValidationError("course_id", "课程不能为空")
	}
	if e.UserID == "" {
		return NewValidationError("user_id", "用户不能为空")
	}
	if e.Amount < 0 {
		return NewValidationError("amount", "金额不能为负")
	}
	if e.Status == "" {
		e.Status = EnrollmentPending
	}
	if e.Status != EnrollmentPending && e.Status != EnrollmentEnrolled &&
		e.Status != EnrollmentCompleted && e.Status != EnrollmentCanceled {
		return NewValidationError("status", "报名状态不合法")
	}
	return nil
}

type EnrollmentFilter struct {
	UserID   string
	CourseID string
	Status   string
}

func (f EnrollmentFilter) Match(e *Enrollment) bool {
	if f.UserID != "" && e.UserID != f.UserID {
		return false
	}
	if f.CourseID != "" && e.CourseID != f.CourseID {
		return false
	}
	if f.Status != "" && e.Status != f.Status {
		return false
	}
	return true
}
