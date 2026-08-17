package service

import (
	"sort"
	"strings"

	"edu/internal/model"
)

// CourseDetail 课程详情聚合视图。
type CourseDetail struct {
	model.Course
	CategoryName   string  `json:"category_name"`
	InstructorName string  `json:"instructor_name"`
	Chapters       int     `json:"chapters"`
	Rating         float64 `json:"rating"`
	ReviewCount    int     `json:"review_count"`
	FavoriteCount  int     `json:"favorite_count"`
}

// GetCourseDetail 返回课程的聚合详情。
func (s *Service) GetCourseDetail(id string) (*CourseDetail, error) {
	c, err := s.store.GetCourse(id)
	if err != nil {
		return nil, err
	}
	detail := &CourseDetail{Course: *c}
	if cat, err := s.store.GetCategory(c.CategoryID); err == nil {
		detail.CategoryName = cat.Name
	}
	if inst, err := s.store.GetInstructor(c.InstructorID); err == nil {
		detail.InstructorName = inst.Name
	}
	detail.Chapters = len(s.store.ListChaptersByCourse(id))
	detail.Rating, detail.ReviewCount, _ = s.CourseRating(id)
	detail.FavoriteCount = s.CourseFavoriteCount(id)
	return detail, nil
}

// SearchCourses 按关键词搜索课程（标题/描述）。
func (s *Service) SearchCourses(keyword string, page, size int) ([]*model.Course, int, error) {
	k := strings.ToLower(strings.TrimSpace(keyword))
	all := s.store.ListCourses()
	matched := make([]*model.Course, 0)
	for _, c := range all {
		if k == "" || strings.Contains(strings.ToLower(c.Title), k) ||
			strings.Contains(strings.ToLower(c.Description), k) {
			matched = append(matched, c)
		}
	}
	sort.Slice(matched, func(i, j int) bool { return matched[i].CreatedAt.After(matched[j].CreatedAt) })
	total := len(matched)
	start := (page - 1) * size
	if start >= total {
		return []*model.Course{}, total, nil
	}
	end := start + size
	if end > total {
		end = total
	}
	return matched[start:end], total, nil
}

// UserDashboard 用户学习看板。
type UserDashboard struct {
	UserID            string `json:"user_id"`
	Enrollments       int    `json:"enrollments"`
	ActiveEnrollments int    `json:"active_enrollments"`
	Completed         int    `json:"completed"`
	Certificates      int    `json:"certificates"`
	Favorites         int    `json:"favorites"`
	Reviews           int    `json:"reviews"`
	TotalProgress     int    `json:"total_progress"`
}

// GetUserDashboard 返回某用户的学习看板统计。
func (s *Service) GetUserDashboard(userID string) (*UserDashboard, error) {
	dash := &UserDashboard{UserID: userID}
	for _, e := range s.store.ListEnrollments() {
		if e.UserID != userID {
			continue
		}
		dash.Enrollments++
		switch e.Status {
		case model.EnrollmentCompleted:
			dash.Completed++
		case model.EnrollmentEnrolled, model.EnrollmentPending:
			dash.ActiveEnrollments++
		}
	}
	for _, cert := range s.store.ListCertificates() {
		if cert.UserID == userID {
			dash.Certificates++
		}
	}
	for _, f := range s.store.ListFavorites() {
		if f.UserID == userID {
			dash.Favorites++
		}
	}
	for _, r := range s.store.ListReviews() {
		if r.UserID == userID {
			dash.Reviews++
		}
	}
	for _, p := range s.store.ListProgress() {
		if p.UserID == userID {
			dash.TotalProgress++
		}
	}
	return dash, nil
}
