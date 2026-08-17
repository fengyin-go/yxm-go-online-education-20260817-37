package model

import (
	"strings"
	"time"
)

// Instructor 讲师。
type Instructor struct {
	ID        string    `json:"id"`
	Name      string    `json:"name"`
	Email     string    `json:"email"`
	Bio       string    `json:"bio"`
	Specialty string    `json:"specialty"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

func (i *Instructor) Validate() error {
	i.Name = strings.TrimSpace(i.Name)
	i.Email = strings.TrimSpace(i.Email)
	if i.Name == "" {
		return NewValidationError("name", "讲师姓名不能为空")
	}
	if i.Email == "" {
		return NewValidationError("email", "讲师邮箱不能为空")
	}
	i.Bio = strings.TrimSpace(i.Bio)
	i.Specialty = strings.TrimSpace(i.Specialty)
	return nil
}

type InstructorFilter struct {
	Specialty string
	Keyword   string
}

func (f InstructorFilter) Match(i *Instructor) bool {
	if f.Specialty != "" && i.Specialty != f.Specialty {
		return false
	}
	if f.Keyword != "" {
		k := strings.ToLower(strings.TrimSpace(f.Keyword))
		if k != "" && !strings.Contains(strings.ToLower(i.Name), k) &&
			!strings.Contains(strings.ToLower(i.Email), k) {
			return false
		}
	}
	return true
}
