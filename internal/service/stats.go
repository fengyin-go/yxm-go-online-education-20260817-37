package service

import (
	"sort"

	"edu/internal/model"
)

// KeyCount 通用键值计数。
type KeyCount struct {
	Key   string `json:"key"`
	Count int    `json:"count"`
}

// CourseStats 课程统计。
type CourseStats struct {
	Total      int        `json:"total"`
	ByStatus   []KeyCount `json:"by_status"`
	ByCategory []KeyCount `json:"by_category"`
	ByLevel    []KeyCount `json:"by_level"`
}

// CourseStats 计算课程多维度统计。
func (s *Service) CourseStats() (*CourseStats, error) {
	courses := s.store.ListCourses()
	stats := &CourseStats{Total: len(courses)}
	statusMap := map[string]int{}
	categoryMap := map[string]int{}
	levelMap := map[string]int{}
	for _, c := range courses {
		statusMap[c.Status]++
		categoryMap[c.CategoryID]++
		levelMap[c.Level]++
	}
	stats.ByStatus = keyCounts(statusMap, func(k string) string {
		return k
	})
	stats.ByCategory = keyCounts(categoryMap, func(k string) string {
		if c, err := s.store.GetCategory(k); err == nil {
			return c.Name
		}
		return k
	})
	stats.ByLevel = keyCounts(levelMap, func(k string) string { return k })
	return stats, nil
}

// EnrollmentStats 报名统计。
type EnrollmentStats struct {
	Total    int        `json:"total"`
	Revenue  int64      `json:"revenue"`
	ByStatus []KeyCount `json:"by_status"`
	ByCourse []KeyCount `json:"by_course"`
}

// EnrollmentStats 计算报名统计与营收（分）。
func (s *Service) EnrollmentStats() (*EnrollmentStats, error) {
	enrollments := s.store.ListEnrollments()
	stats := &EnrollmentStats{Total: len(enrollments)}
	statusMap := map[string]int{}
	courseMap := map[string]int{}
	for _, e := range enrollments {
		statusMap[e.Status]++
		courseMap[e.CourseID]++
		if e.Status != model.EnrollmentCanceled {
			stats.Revenue += e.Amount
		}
	}
	stats.ByStatus = keyCounts(statusMap, func(k string) string { return k })
	stats.ByCourse = keyCounts(courseMap, func(k string) string {
		if c, err := s.store.GetCourse(k); err == nil {
			return c.Title
		}
		return k
	})
	return stats, nil
}

// PopularCourse 热门课程条目。
type PopularCourse struct {
	CourseID    string  `json:"course_id"`
	CourseTitle string  `json:"course_title"`
	Students    int     `json:"students"`
	Rating      float64 `json:"rating"`
}

// PopularCourses 按报名人数返回热门课程 TOP N。
func (s *Service) PopularCourses(n int) ([]PopularCourse, error) {
	if n <= 0 {
		n = 10
	}
	enrollments := s.store.ListEnrollments()
	countMap := map[string]int{}
	for _, e := range enrollments {
		if e.Status != model.EnrollmentCanceled {
			countMap[e.CourseID]++
		}
	}
	result := make([]PopularCourse, 0, len(countMap))
	for cid, c := range countMap {
		title := cid
		if course, err := s.store.GetCourse(cid); err == nil {
			title = course.Title
		}
		rating, _, _ := s.CourseRating(cid)
		result = append(result, PopularCourse{CourseID: cid, CourseTitle: title, Students: c, Rating: rating})
	}
	sort.Slice(result, func(i, j int) bool { return result[i].Students > result[j].Students })
	if len(result) > n {
		result = result[:n]
	}
	return result, nil
}

// InstructorStats 讲师统计。
type InstructorStats struct {
	InstructorID   string `json:"instructor_id"`
	InstructorName string `json:"instructor_name"`
	Courses        int    `json:"courses"`
	Students       int    `json:"students"`
}

// ListInstructorStats 统计每位讲师的课程数与累计学员数。
func (s *Service) ListInstructorStats() ([]InstructorStats, error) {
	instructors := s.store.ListInstructors()
	courses := s.store.ListCourses()
	result := make([]InstructorStats, 0, len(instructors))
	for _, inst := range instructors {
		is := InstructorStats{InstructorID: inst.ID, InstructorName: inst.Name}
		studentSet := map[string]bool{}
		for _, c := range courses {
			if c.InstructorID == inst.ID {
				is.Courses++
				for _, e := range s.store.ListEnrollments() {
					if e.CourseID == c.ID && e.Status != model.EnrollmentCanceled {
						studentSet[e.UserID] = true
					}
				}
			}
		}
		is.Students = len(studentSet)
		result = append(result, is)
	}
	sort.Slice(result, func(i, j int) bool { return result[i].Students > result[j].Students })
	return result, nil
}

// LearningStats 学习进度统计。
type LearningStats struct {
	TotalProgress    int     `json:"total_progress"`
	CompletedChapter int     `json:"completed_chapters"`
	CompletionRate   float64 `json:"completion_rate"`
	ActiveUsers      int     `json:"active_users"`
}

// LearningStats 计算整体学习进度与完成率。
func (s *Service) LearningStats() (*LearningStats, error) {
	progresses := s.store.ListProgress()
	stats := &LearningStats{TotalProgress: len(progresses)}
	userSet := map[string]bool{}
	for _, p := range progresses {
		userSet[p.UserID] = true
		if p.Status == model.ProgressCompleted {
			stats.CompletedChapter++
		}
	}
	stats.ActiveUsers = len(userSet)
	if stats.TotalProgress > 0 {
		stats.CompletionRate = float64(stats.CompletedChapter) / float64(stats.TotalProgress)
	}
	return stats, nil
}

// keyCounts 将 map 计数转为排序后的 KeyCount 列表。
func keyCounts(m map[string]int, name func(string) string) []KeyCount {
	result := make([]KeyCount, 0, len(m))
	for k, c := range m {
		result = append(result, KeyCount{Key: name(k), Count: c})
	}
	sort.Slice(result, func(i, j int) bool { return result[i].Count > result[j].Count })
	return result
}
