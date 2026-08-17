package service

import (
	"testing"

	"edu/internal/config"
	"edu/internal/model"
	"edu/internal/store"
	"edu/pkg/logger"
)

func newTestService() *Service {
	cfg := &config.Config{MaxPageSize: 100}
	log := logger.NewLevel(logger.LevelError)
	return New(store.NewMemoryStore(), log, cfg)
}

// setupCourse 构造基础数据：分类 + 讲师 + 已发布课程（含两个章节）。
func setupCourse(t *testing.T) (*Service, *model.Course) {
	t.Helper()
	s := newTestService()
	cat, err := s.CreateCategory(model.Category{Name: "编程"})
	if err != nil {
		t.Fatalf("create category: %v", err)
	}
	inst, err := s.CreateInstructor(model.Instructor{Name: "王老师", Email: "wang@x.com"})
	if err != nil {
		t.Fatalf("create instructor: %v", err)
	}
	course, err := s.CreateCourse(model.Course{Title: "Go 入门", CategoryID: cat.ID, InstructorID: inst.ID, Price: 9900})
	if err != nil {
		t.Fatalf("create course: %v", err)
	}
	if _, err := s.AddChapter(course.ID, model.Chapter{Title: "第一章", Order: 1}); err != nil {
		t.Fatalf("add chapter1: %v", err)
	}
	if _, err := s.AddChapter(course.ID, model.Chapter{Title: "第二章", Order: 2}); err != nil {
		t.Fatalf("add chapter2: %v", err)
	}
	published, err := s.PublishCourse(course.ID)
	if err != nil {
		t.Fatalf("publish: %v", err)
	}
	return s, published
}

func TestCoursePublishRequiresChapter(t *testing.T) {
	s := newTestService()
	cat, _ := s.CreateCategory(model.Category{Name: "编程"})
	inst, _ := s.CreateInstructor(model.Instructor{Name: "王老师", Email: "w@x.com"})
	course, _ := s.CreateCourse(model.Course{Title: "空课程", CategoryID: cat.ID, InstructorID: inst.ID})
	if _, err := s.PublishCourse(course.ID); err == nil {
		t.Fatalf("expect error publishing course without chapters")
	}
}

func TestCourseStateMachine(t *testing.T) {
	s, course := setupCourse(t)
	// 已发布 -> 下架
	offline, err := s.OfflineCourse(course.ID)
	if err != nil {
		t.Fatalf("offline: %v", err)
	}
	if offline.Status != model.CourseOffline {
		t.Fatalf("status = %s, want offline", offline.Status)
	}
	// 已下架 -> 重新发布
	repub, err := s.PublishCourse(course.ID)
	if err != nil {
		t.Fatalf("republish: %v", err)
	}
	if repub.Status != model.CoursePublished {
		t.Fatalf("status = %s, want published", repub.Status)
	}
}

func TestCourseDeleteBlockedByEnrollment(t *testing.T) {
	s, course := setupCourse(t)
	if _, err := s.Enroll(course.ID, "u1"); err != nil {
		t.Fatalf("enroll: %v", err)
	}
	if err := s.DeleteCourse(course.ID); err == nil {
		t.Fatalf("expect error deleting course with enrollment")
	}
}

func TestEnrollFlow(t *testing.T) {
	s, course := setupCourse(t)
	e, err := s.Enroll(course.ID, "u1")
	if err != nil {
		t.Fatalf("enroll: %v", err)
	}
	if e.Status != model.EnrollmentPending || e.Amount != 9900 {
		t.Fatalf("status=%s amount=%d", e.Status, e.Amount)
	}
	// 重复报名冲突
	if _, err := s.Enroll(course.ID, "u1"); err == nil {
		t.Fatalf("expect conflict on duplicate enroll")
	}
	// 确认 -> enrolled，学生数 +1
	e, err = s.ConfirmEnrollment(e.ID)
	if err != nil {
		t.Fatalf("confirm: %v", err)
	}
	if e.Status != model.EnrollmentEnrolled {
		t.Fatalf("status = %s, want enrolled", e.Status)
	}
	c, _ := s.GetCourse(course.ID)
	if c.StudentCount != 1 {
		t.Fatalf("student count = %d, want 1", c.StudentCount)
	}
	// 完成 -> completed + 颁发证书
	e, err = s.CompleteEnrollment(e.ID)
	if err != nil {
		t.Fatalf("complete: %v", err)
	}
	if e.Status != model.EnrollmentCompleted {
		t.Fatalf("status = %s, want completed", e.Status)
	}
	certs, total, _ := s.ListCertificates(model.CertificateFilter{UserID: "u1"}, 1, 10)
	if total != 1 || len(certs) != 1 {
		t.Fatalf("certificate count = %d, want 1", total)
	}
}

func TestEnrollmentCancel(t *testing.T) {
	s, course := setupCourse(t)
	e, _ := s.Enroll(course.ID, "u1")
	e, err := s.CancelEnrollment(e.ID)
	if err != nil {
		t.Fatalf("cancel: %v", err)
	}
	if e.Status != model.EnrollmentCanceled {
		t.Fatalf("status = %s, want canceled", e.Status)
	}
	// 取消后可重新报名
	if _, err := s.Enroll(course.ID, "u1"); err != nil {
		t.Fatalf("re-enroll after cancel: %v", err)
	}
}

func TestProgressFlowAutoComplete(t *testing.T) {
	s, course := setupCourse(t)
	e, _ := s.Enroll(course.ID, "u1")
	e, _ = s.ConfirmEnrollment(e.ID)

	chapters, _ := s.CourseChapters(course.ID)
	// 开始学习第一章
	p1, err := s.StartProgress(e.ID, chapters[0].ID, "u1")
	if err != nil {
		t.Fatalf("start progress: %v", err)
	}
	// 完成第一章
	if _, err := s.UpdateProgress(p1.ID, 100); err != nil {
		t.Fatalf("update progress1: %v", err)
	}
	// 此时报名仍为 enrolled（还有一章未学）
	e, _ = s.GetEnrollment(e.ID)
	if e.Status != model.EnrollmentEnrolled {
		t.Fatalf("status after chapter1 = %s, want enrolled", e.Status)
	}
	// 开始并完成第二章
	p2, _ := s.StartProgress(e.ID, chapters[1].ID, "u1")
	if _, err := s.UpdateProgress(p2.ID, 100); err != nil {
		t.Fatalf("update progress2: %v", err)
	}
	// 全部章节完成 -> 报名自动完成 + 颁发证书
	e, _ = s.GetEnrollment(e.ID)
	if e.Status != model.EnrollmentCompleted {
		t.Fatalf("status = %s, want completed", e.Status)
	}
}

func TestProgressRequiresEnrolled(t *testing.T) {
	s, course := setupCourse(t)
	e, _ := s.Enroll(course.ID, "u1")
	chapters, _ := s.CourseChapters(course.ID)
	if _, err := s.StartProgress(e.ID, chapters[0].ID, "u1"); err == nil {
		t.Fatalf("expect error starting progress before enrollment confirmed")
	}
}

func TestProgressUserMismatch(t *testing.T) {
	s, course := setupCourse(t)
	e, _ := s.Enroll(course.ID, "u1")
	e, _ = s.ConfirmEnrollment(e.ID)
	chapters, _ := s.CourseChapters(course.ID)
	if _, err := s.StartProgress(e.ID, chapters[0].ID, "other-user"); err == nil {
		t.Fatalf("expect error for user mismatch")
	}
}

func TestReviewRequiresEnrollment(t *testing.T) {
	s, course := setupCourse(t)
	if _, err := s.CreateReview(model.Review{CourseID: course.ID, UserID: "u1", Rating: 5}); err == nil {
		t.Fatalf("expect error reviewing without enrollment")
	}
}

func TestReviewAndRating(t *testing.T) {
	s, course := setupCourse(t)
	e, _ := s.Enroll(course.ID, "u1")
	e, _ = s.ConfirmEnrollment(e.ID)
	if _, err := s.CreateReview(model.Review{CourseID: course.ID, UserID: "u1", Rating: 5}); err != nil {
		t.Fatalf("create review: %v", err)
	}
	if _, err := s.CreateReview(model.Review{CourseID: course.ID, UserID: "u1", Rating: 3}); err != nil {
		t.Fatalf("create review2: %v", err)
	}
	rating, count, err := s.CourseRating(course.ID)
	if err != nil || count != 2 {
		t.Fatalf("rating: %v count=%d", err, count)
	}
	if rating != 4.0 {
		t.Fatalf("avg rating = %v, want 4.0", rating)
	}
}

func TestCourseStats(t *testing.T) {
	s, _ := setupCourse(t)
	stats, err := s.CourseStats()
	if err != nil {
		t.Fatalf("course stats: %v", err)
	}
	if stats.Total != 1 {
		t.Fatalf("total = %d, want 1", stats.Total)
	}
}

func TestEnrollmentStats(t *testing.T) {
	s, course := setupCourse(t)
	s.Enroll(course.ID, "u1")
	s.Enroll(course.ID, "u2")
	stats, err := s.EnrollmentStats()
	if err != nil {
		t.Fatalf("enrollment stats: %v", err)
	}
	if stats.Total != 2 {
		t.Fatalf("total = %d, want 2", stats.Total)
	}
	if stats.Revenue != 19800 {
		t.Fatalf("revenue = %d, want 19800", stats.Revenue)
	}
}

func TestPopularCourses(t *testing.T) {
	s, course := setupCourse(t)
	for i := 0; i < 3; i++ {
		s.Enroll(course.ID, "u"+string(rune('a'+i)))
	}
	popular, err := s.PopularCourses(10)
	if err != nil || len(popular) != 1 {
		t.Fatalf("popular: %v len=%d", err, len(popular))
	}
	if popular[0].Students != 3 {
		t.Fatalf("students = %d, want 3", popular[0].Students)
	}
}

func TestInstructorStats(t *testing.T) {
	s, course := setupCourse(t)
	s.Enroll(course.ID, "u1")
	stats, err := s.ListInstructorStats()
	if err != nil || len(stats) != 1 {
		t.Fatalf("instructor stats: %v len=%d", err, len(stats))
	}
	if stats[0].Courses != 1 || stats[0].Students != 1 {
		t.Fatalf("courses=%d students=%d", stats[0].Courses, stats[0].Students)
	}
}

func TestLearningStats(t *testing.T) {
	s, course := setupCourse(t)
	e, _ := s.Enroll(course.ID, "u1")
	e, _ = s.ConfirmEnrollment(e.ID)
	chapters, _ := s.CourseChapters(course.ID)
	p, _ := s.StartProgress(e.ID, chapters[0].ID, "u1")
	s.UpdateProgress(p.ID, 100)

	stats, err := s.LearningStats()
	if err != nil {
		t.Fatalf("learning stats: %v", err)
	}
	if stats.TotalProgress != 1 || stats.CompletedChapter != 1 {
		t.Fatalf("total=%d completed=%d", stats.TotalProgress, stats.CompletedChapter)
	}
	if stats.ActiveUsers != 1 {
		t.Fatalf("active users = %d, want 1", stats.ActiveUsers)
	}
}

func TestExportAndImport(t *testing.T) {
	s, course := setupCourse(t)
	s.Enroll(course.ID, "u1")

	exported, err := s.ExportCourses()
	if err != nil || len(exported) != 1 {
		t.Fatalf("export courses: %v len=%d", err, len(exported))
	}
	if exported[0].Chapters != 2 || exported[0].CategoryName != "编程" {
		t.Fatalf("exported item: %+v", exported[0])
	}

	enrollExported, err := s.ExportEnrollments()
	if err != nil || len(enrollExported) != 1 {
		t.Fatalf("export enrollments: %v len=%d", err, len(enrollExported))
	}

	// 导入新课程
	result, err := s.ImportCourses([]CourseImportItem{
		{Title: "Python 入门", CategoryName: "编程", InstructorName: "王老师", Level: model.LevelBeginner, Price: 8800},
		{Title: "无效课程", CategoryName: "不存在分类", InstructorName: "王老师", Price: 100},
	})
	if err != nil {
		t.Fatalf("import: %v", err)
	}
	if result.Success != 1 || result.Failed != 1 {
		t.Fatalf("import success=%d failed=%d", result.Success, result.Failed)
	}
}

func TestListFilters(t *testing.T) {
	s, course := setupCourse(t)
	s.Enroll(course.ID, "u1")

	// 课程过滤
	items, total, _ := s.ListCourses(model.CourseFilter{Level: model.LevelBeginner}, 1, 10)
	if total != 1 || len(items) != 1 {
		t.Fatalf("course filter: total=%d len=%d", total, len(items))
	}
	// 报名过滤
	enrolls, total, _ := s.ListEnrollments(model.EnrollmentFilter{UserID: "u1"}, 1, 10)
	if total != 1 || len(enrolls) != 1 {
		t.Fatalf("enrollment filter: total=%d len=%d", total, len(enrolls))
	}
	// 空结果分页
	_, total, _ = s.ListEnrollments(model.EnrollmentFilter{UserID: "nobody"}, 1, 10)
	if total != 0 {
		t.Fatalf("empty filter total = %d", total)
	}
}

func TestPagination(t *testing.T) {
	s := newTestService()
	cat, _ := s.CreateCategory(model.Category{Name: "编程"})
	inst, _ := s.CreateInstructor(model.Instructor{Name: "王老师", Email: "w@x.com"})
	for i := 0; i < 5; i++ {
		s.CreateCourse(model.Course{Title: "课程" + string(rune('A'+i)), CategoryID: cat.ID, InstructorID: inst.ID})
	}
	items, total, _ := s.ListCourses(model.CourseFilter{}, 1, 2)
	if total != 5 || len(items) != 2 {
		t.Fatalf("page1 total=%d len=%d", total, len(items))
	}
	items, total, _ = s.ListCourses(model.CourseFilter{}, 3, 2)
	if total != 5 || len(items) != 1 {
		t.Fatalf("page3 total=%d len=%d", total, len(items))
	}
}

func TestCertificateFilter(t *testing.T) {
	s, course := setupCourse(t)
	e, _ := s.Enroll(course.ID, "u1")
	e, _ = s.ConfirmEnrollment(e.ID)
	s.CompleteEnrollment(e.ID)

	items, total, _ := s.ListCertificates(model.CertificateFilter{CourseID: course.ID}, 1, 10)
	if total != 1 || len(items) != 1 {
		t.Fatalf("certificate filter: total=%d len=%d", total, len(items))
	}
	// 时间字段非零
	if items[0].IssuedAt.IsZero() {
		t.Fatalf("issued at is zero")
	}
}

func TestFavoriteFlow(t *testing.T) {
	s, course := setupCourse(t)
	f, err := s.Favorite("u1", course.ID)
	if err != nil {
		t.Fatalf("favorite: %v", err)
	}
	// 重复收藏冲突
	if _, err := s.Favorite("u1", course.ID); err == nil {
		t.Fatalf("expect conflict on duplicate favorite")
	}
	if !s.IsFavorited("u1", course.ID) {
		t.Fatalf("expect favorited")
	}
	if s.CourseFavoriteCount(course.ID) != 1 {
		t.Fatalf("favorite count = %d, want 1", s.CourseFavoriteCount(course.ID))
	}
	// 收藏不存在的课程 -> 404
	if _, err := s.Favorite("u1", "missing"); err == nil {
		t.Fatalf("expect error favoriting missing course")
	}
	// 取消收藏
	if err := s.Unfavorite("u1", course.ID); err != nil {
		t.Fatalf("unfavorite: %v", err)
	}
	if s.IsFavorited("u1", course.ID) {
		t.Fatalf("expect not favorited after unfavorite")
	}
	// 取消不存在的收藏 -> not found
	if err := s.Unfavorite("u1", course.ID); err == nil {
		t.Fatalf("expect not found on re-unfavorite")
	}
	_ = f
}

func TestQuizFlow(t *testing.T) {
	s, course := setupCourse(t)
	q, err := s.CreateQuiz(model.Quiz{
		CourseID: course.ID, Title: "期末测验", PassScore: 60,
		Questions: []model.Question{
			{Content: "1+1=?", Options: []string{"1", "2", "3"}, Answer: 1, Score: 50},
			{Content: "2+2=?", Options: []string{"3", "4"}, Answer: 1, Score: 50},
		},
	})
	if err != nil {
		t.Fatalf("create quiz: %v", err)
	}
	// 全对 -> 通过
	result, err := s.SubmitQuiz(q.ID, "u1", []int{1, 1})
	if err != nil {
		t.Fatalf("submit: %v", err)
	}
	if result.Score != 100 || !result.Passed || result.CorrectNum != 2 {
		t.Fatalf("result = %+v", result)
	}
	// 全错 -> 不通过
	result, _ = s.SubmitQuiz(q.ID, "u1", []int{0, 0})
	if result.Score != 0 || result.Passed {
		t.Fatalf("wrong result = %+v", result)
	}
	// 答案数量不符 -> 校验错误
	if _, err := s.SubmitQuiz(q.ID, "u1", []int{1}); err == nil {
		t.Fatalf("expect error for answer count mismatch")
	}
	// 选项下标越界
	if _, err := s.SubmitQuiz(q.ID, "u1", []int{5, 1}); err == nil {
		t.Fatalf("expect error for out-of-range answer")
	}
}

func TestQuizValidation(t *testing.T) {
	s, course := setupCourse(t)
	// 及格分超过总分 -> 校验失败
	if _, err := s.CreateQuiz(model.Quiz{
		CourseID: course.ID, Title: "坏测验", PassScore: 999,
		Questions: []model.Question{{Content: "x", Options: []string{"a", "b"}, Answer: 0, Score: 10}},
	}); err == nil {
		t.Fatalf("expect error for pass score > total")
	}
	// 题目选项不足 -> 校验失败
	if _, err := s.CreateQuiz(model.Quiz{
		CourseID: course.ID, Title: "坏测验2", PassScore: 5,
		Questions: []model.Question{{Content: "x", Options: []string{"a"}, Answer: 0, Score: 10}},
	}); err == nil {
		t.Fatalf("expect error for single option")
	}
}

func TestCourseDetail(t *testing.T) {
	s, course := setupCourse(t)
	s.Favorite("u1", course.ID)
	e, _ := s.Enroll(course.ID, "u1")
	s.ConfirmEnrollment(e.ID)
	s.CreateReview(model.Review{CourseID: course.ID, UserID: "u1", Rating: 5})

	detail, err := s.GetCourseDetail(course.ID)
	if err != nil {
		t.Fatalf("detail: %v", err)
	}
	if detail.CategoryName != "编程" || detail.InstructorName != "王老师" {
		t.Fatalf("detail names: %+v", detail)
	}
	if detail.Chapters != 2 || detail.FavoriteCount != 1 || detail.ReviewCount != 1 {
		t.Fatalf("detail counts: %+v", detail)
	}
	if detail.Rating != 5.0 {
		t.Fatalf("rating = %v", detail.Rating)
	}
}

func TestSearchCourses(t *testing.T) {
	s, _ := setupCourse(t)
	items, total, err := s.SearchCourses("Go", 1, 10)
	if err != nil || total != 1 || len(items) != 1 {
		t.Fatalf("search: %v total=%d len=%d", err, total, len(items))
	}
	_, total, _ = s.SearchCourses("不存在", 1, 10)
	if total != 0 {
		t.Fatalf("empty search total = %d", total)
	}
}

func TestUserDashboard(t *testing.T) {
	s, course := setupCourse(t)
	e, _ := s.Enroll(course.ID, "u1")
	s.ConfirmEnrollment(e.ID)
	s.CompleteEnrollment(e.ID)
	s.Favorite("u1", course.ID)
	s.CreateReview(model.Review{CourseID: course.ID, UserID: "u1", Rating: 5})

	dash, err := s.GetUserDashboard("u1")
	if err != nil {
		t.Fatalf("dashboard: %v", err)
	}
	if dash.Enrollments != 1 || dash.Completed != 1 || dash.Certificates != 1 || dash.Favorites != 1 || dash.Reviews != 1 {
		t.Fatalf("dashboard = %+v", dash)
	}
}
