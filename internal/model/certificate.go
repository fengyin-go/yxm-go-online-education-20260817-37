package model

import (
	"strings"
	"time"
)

// Certificate 结课证书，报名完成课程后自动颁发。
type Certificate struct {
	ID           string    `json:"id"`
	EnrollmentID string    `json:"enrollment_id"`
	CourseID     string    `json:"course_id"`
	UserID       string    `json:"user_id"`
	Code         string    `json:"code"`
	IssuedAt     time.Time `json:"issued_at"`
}

func (c *Certificate) Validate() error {
	c.UserID = strings.TrimSpace(c.UserID)
	if c.EnrollmentID == "" {
		return NewValidationError("enrollment_id", "报名记录不能为空")
	}
	if c.CourseID == "" {
		return NewValidationError("course_id", "课程不能为空")
	}
	if c.UserID == "" {
		return NewValidationError("user_id", "用户不能为空")
	}
	if c.Code == "" {
		return NewValidationError("code", "证书编号不能为空")
	}
	return nil
}

type CertificateFilter struct {
	UserID   string
	CourseID string
}

func (f CertificateFilter) Match(c *Certificate) bool {
	if f.UserID != "" && c.UserID != f.UserID {
		return false
	}
	if f.CourseID != "" && c.CourseID != f.CourseID {
		return false
	}
	return true
}
