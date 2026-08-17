package service

import (
	"edu/internal/model"
)

// CourseExportItem 课程导出条目。
type CourseExportItem struct {
	ID             string  `json:"id"`
	Title          string  `json:"title"`
	CategoryName   string  `json:"category_name"`
	InstructorName string  `json:"instructor_name"`
	Level          string  `json:"level"`
	Price          int64   `json:"price"`
	Status         string  `json:"status"`
	Chapters       int     `json:"chapters"`
	Students       int     `json:"students"`
	Rating         float64 `json:"rating"`
}

// ExportCourses 导出全部课程的汇总数据（含关联名称、章节数、评分）。
func (s *Service) ExportCourses() ([]CourseExportItem, error) {
	courses := s.store.ListCourses()
	result := make([]CourseExportItem, 0, len(courses))
	for _, c := range courses {
		item := CourseExportItem{
			ID:       c.ID,
			Title:    c.Title,
			Level:    c.Level,
			Price:    c.Price,
			Status:   c.Status,
			Chapters: len(s.store.ListChaptersByCourse(c.ID)),
			Students: c.StudentCount,
		}
		if cat, err := s.store.GetCategory(c.CategoryID); err == nil {
			item.CategoryName = cat.Name
		}
		if inst, err := s.store.GetInstructor(c.InstructorID); err == nil {
			item.InstructorName = inst.Name
		}
		rating, _, _ := s.CourseRating(c.ID)
		item.Rating = rating
		result = append(result, item)
	}
	return result, nil
}

// EnrollmentExportItem 报名导出条目。
type EnrollmentExportItem struct {
	ID          string `json:"id"`
	CourseTitle string `json:"course_title"`
	UserID      string `json:"user_id"`
	Status      string `json:"status"`
	Amount      int64  `json:"amount"`
}

// ExportEnrollments 导出全部报名记录。
func (s *Service) ExportEnrollments() ([]EnrollmentExportItem, error) {
	enrollments := s.store.ListEnrollments()
	result := make([]EnrollmentExportItem, 0, len(enrollments))
	for _, e := range enrollments {
		item := EnrollmentExportItem{
			ID:     e.ID,
			UserID: e.UserID,
			Status: e.Status,
			Amount: e.Amount,
		}
		if c, err := s.store.GetCourse(e.CourseID); err == nil {
			item.CourseTitle = c.Title
		}
		result = append(result, item)
	}
	return result, nil
}

// CourseImportItem 课程导入条目。
type CourseImportItem struct {
	Title          string `json:"title"`
	Description    string `json:"description"`
	CategoryName   string `json:"category_name"`
	InstructorName string `json:"instructor_name"`
	Level          string `json:"level"`
	Price          int64  `json:"price"`
}

// ImportResult 导入结果汇总。
type ImportResult struct {
	Success int      `json:"success"`
	Failed  int      `json:"failed"`
	Errors  []string `json:"errors,omitempty"`
}

// ImportCourses 批量导入课程：按分类名/讲师名解析外键。
func (s *Service) ImportCourses(items []CourseImportItem) (*ImportResult, error) {
	result := &ImportResult{}
	for _, item := range items {
		category, err := s.store.GetCategoryByName(item.CategoryName)
		if err != nil {
			result.Failed++
			result.Errors = append(result.Errors, "课程「"+item.Title+"」分类不存在: "+item.CategoryName)
			continue
		}
		var instructorID string
		for _, inst := range s.store.ListInstructors() {
			if inst.Name == item.InstructorName {
				instructorID = inst.ID
				break
			}
		}
		if instructorID == "" {
			result.Failed++
			result.Errors = append(result.Errors, "课程「"+item.Title+"」讲师不存在: "+item.InstructorName)
			continue
		}
		_, err = s.CreateCourse(model.Course{
			Title:        item.Title,
			Description:  item.Description,
			CategoryID:   category.ID,
			InstructorID: instructorID,
			Level:        item.Level,
			Price:        item.Price,
		})
		if err != nil {
			result.Failed++
			result.Errors = append(result.Errors, "课程「"+item.Title+"」导入失败: "+err.Error())
			continue
		}
		result.Success++
	}
	return result, nil
}
