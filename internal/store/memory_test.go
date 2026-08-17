package store

import (
	"testing"
	"time"

	"edu/internal/model"
)

func newTestStore() *MemoryStore { return NewMemoryStore() }

func TestCategoryCRUD(t *testing.T) {
	s := newTestStore()
	if err := s.CreateCategory(&model.Category{ID: "c1", Name: "编程"}); err != nil {
		t.Fatalf("create: %v", err)
	}
	if err := s.CreateCategory(&model.Category{ID: "c2", Name: "编程"}); err != ErrConflict {
		t.Fatalf("expect conflict, got %v", err)
	}
	got, err := s.GetCategory("c1")
	if err != nil {
		t.Fatalf("get: %v", err)
	}
	if got.Name != "编程" {
		t.Fatalf("name = %s", got.Name)
	}
	if _, err := s.GetCategory("missing"); err != ErrNotFound {
		t.Fatalf("expect not found, got %v", err)
	}
	if n := len(s.ListCategories()); n != 1 {
		t.Fatalf("list len = %d, want 1", n)
	}
	got.Name = "前端"
	if err := s.UpdateCategory(got); err != nil {
		t.Fatalf("update: %v", err)
	}
	if err := s.DeleteCategory("c1"); err != nil {
		t.Fatalf("delete: %v", err)
	}
	if err := s.DeleteCategory("c1"); err != ErrNotFound {
		t.Fatalf("expect not found on re-delete, got %v", err)
	}
}

func TestInstructorCRUD(t *testing.T) {
	s := newTestStore()
	if err := s.CreateInstructor(&model.Instructor{ID: "i1", Name: "王老师", Email: "wang@x.com"}); err != nil {
		t.Fatalf("create: %v", err)
	}
	if err := s.CreateInstructor(&model.Instructor{ID: "i2", Name: "李老师", Email: "wang@x.com"}); err != ErrConflict {
		t.Fatalf("expect conflict by email, got %v", err)
	}
	got, _ := s.GetInstructor("i1")
	got.Bio = "资深讲师"
	if err := s.UpdateInstructor(got); err != nil {
		t.Fatalf("update: %v", err)
	}
	if err := s.DeleteInstructor("i1"); err != nil {
		t.Fatalf("delete: %v", err)
	}
	if _, err := s.GetInstructor("i1"); err != ErrNotFound {
		t.Fatalf("expect not found, got %v", err)
	}
}

func TestCourseCRUD(t *testing.T) {
	s := newTestStore()
	c := &model.Course{ID: "course1", Title: "Go 入门", CategoryID: "c1", InstructorID: "i1"}
	if err := s.CreateCourse(c); err != nil {
		t.Fatalf("create: %v", err)
	}
	if err := s.CreateCourse(&model.Course{ID: "course2", Title: "Go 入门", CategoryID: "c1", InstructorID: "i1"}); err != ErrConflict {
		t.Fatalf("expect conflict by title, got %v", err)
	}
	got, _ := s.GetCourse("course1")
	got.Price = 9900
	if err := s.UpdateCourse(got); err != nil {
		t.Fatalf("update: %v", err)
	}
	byTitle, _ := s.GetCourseByTitle("Go 入门")
	if byTitle.Price != 9900 {
		t.Fatalf("by title price = %d", byTitle.Price)
	}
	if err := s.DeleteCourse("course1"); err != nil {
		t.Fatalf("delete: %v", err)
	}
}

func TestChapterCRUD(t *testing.T) {
	s := newTestStore()
	if err := s.CreateChapter(&model.Chapter{ID: "ch1", CourseID: "course1", Title: "第一章", Order: 1}); err != nil {
		t.Fatalf("create: %v", err)
	}
	if err := s.CreateChapter(&model.Chapter{ID: "ch2", CourseID: "course1", Title: "第二章", Order: 1}); err != ErrConflict {
		t.Fatalf("expect conflict by order, got %v", err)
	}
	if got := s.ListChaptersByCourse("course1"); len(got) != 1 {
		t.Fatalf("chapters by course len = %d", len(got))
	}
	got, _ := s.GetChapter("ch1")
	got.Duration = 30
	if err := s.UpdateChapter(got); err != nil {
		t.Fatalf("update: %v", err)
	}
	if err := s.DeleteChapter("ch1"); err != nil {
		t.Fatalf("delete: %v", err)
	}
}

func TestEnrollmentCRUD(t *testing.T) {
	s := newTestStore()
	e := &model.Enrollment{ID: "e1", CourseID: "course1", UserID: "u1", Status: model.EnrollmentPending}
	if err := s.CreateEnrollment(e); err != nil {
		t.Fatalf("create: %v", err)
	}
	// 同用户同课程非取消状态冲突
	if err := s.CreateEnrollment(&model.Enrollment{ID: "e2", CourseID: "course1", UserID: "u1", Status: model.EnrollmentPending}); err != ErrConflict {
		t.Fatalf("expect conflict, got %v", err)
	}
	got, _ := s.GetEnrollment("e1")
	got.Status = model.EnrollmentEnrolled
	if err := s.UpdateEnrollment(got); err != nil {
		t.Fatalf("update: %v", err)
	}
	if err := s.DeleteEnrollment("e1"); err != nil {
		t.Fatalf("delete: %v", err)
	}
}

func TestProgressCRUD(t *testing.T) {
	s := newTestStore()
	p := &model.Progress{ID: "p1", EnrollmentID: "e1", ChapterID: "ch1", UserID: "u1", Percent: 0}
	if err := s.CreateProgress(p); err != nil {
		t.Fatalf("create: %v", err)
	}
	// 同报名同章节冲突
	if err := s.CreateProgress(&model.Progress{ID: "p2", EnrollmentID: "e1", ChapterID: "ch1", UserID: "u1"}); err != ErrConflict {
		t.Fatalf("expect conflict, got %v", err)
	}
	got, _ := s.GetProgress("p1")
	got.Percent = 100
	if err := s.UpdateProgress(got); err != nil {
		t.Fatalf("update: %v", err)
	}
	if err := s.DeleteProgress("p1"); err != nil {
		t.Fatalf("delete: %v", err)
	}
}

func TestReviewCRUD(t *testing.T) {
	s := newTestStore()
	r := &model.Review{ID: "r1", CourseID: "course1", UserID: "u1", Rating: 5, CreatedAt: time.Now()}
	if err := s.CreateReview(r); err != nil {
		t.Fatalf("create: %v", err)
	}
	if _, err := s.GetReview("r1"); err != nil {
		t.Fatalf("get: %v", err)
	}
	if n := len(s.ListReviews()); n != 1 {
		t.Fatalf("list len = %d", n)
	}
	if err := s.DeleteReview("r1"); err != nil {
		t.Fatalf("delete: %v", err)
	}
	if _, err := s.GetReview("r1"); err != ErrNotFound {
		t.Fatalf("expect not found, got %v", err)
	}
}

func TestCertificateCRUD(t *testing.T) {
	s := newTestStore()
	cert := &model.Certificate{ID: "cert1", EnrollmentID: "e1", CourseID: "course1", UserID: "u1", Code: "CERT-ABC"}
	if err := s.CreateCertificate(cert); err != nil {
		t.Fatalf("create: %v", err)
	}
	// 同报名重复颁发冲突
	if err := s.CreateCertificate(&model.Certificate{ID: "cert2", EnrollmentID: "e1", CourseID: "course1", UserID: "u1", Code: "CERT-DEF"}); err != ErrConflict {
		t.Fatalf("expect conflict, got %v", err)
	}
	if _, err := s.GetCertificate("cert1"); err != nil {
		t.Fatalf("get: %v", err)
	}
	if n := len(s.ListCertificates()); n != 1 {
		t.Fatalf("list len = %d", n)
	}
}

func TestUpdateNotFound(t *testing.T) {
	s := newTestStore()
	if err := s.UpdateCategory(&model.Category{ID: "missing", Name: "x"}); err != ErrNotFound {
		t.Fatalf("expect not found, got %v", err)
	}
	if err := s.UpdateInstructor(&model.Instructor{ID: "missing"}); err != ErrNotFound {
		t.Fatalf("expect not found, got %v", err)
	}
	if err := s.UpdateCourse(&model.Course{ID: "missing"}); err != ErrNotFound {
		t.Fatalf("expect not found, got %v", err)
	}
	if err := s.UpdateChapter(&model.Chapter{ID: "missing"}); err != ErrNotFound {
		t.Fatalf("expect not found, got %v", err)
	}
	if err := s.UpdateEnrollment(&model.Enrollment{ID: "missing"}); err != ErrNotFound {
		t.Fatalf("expect not found, got %v", err)
	}
	if err := s.UpdateProgress(&model.Progress{ID: "missing"}); err != ErrNotFound {
		t.Fatalf("expect not found, got %v", err)
	}
}

func TestFavoriteCRUD(t *testing.T) {
	s := newTestStore()
	f := &model.Favorite{ID: "f1", UserID: "u1", CourseID: "course1"}
	if err := s.CreateFavorite(f); err != nil {
		t.Fatalf("create: %v", err)
	}
	// 同用户同课程冲突
	if err := s.CreateFavorite(&model.Favorite{ID: "f2", UserID: "u1", CourseID: "course1"}); err != ErrConflict {
		t.Fatalf("expect conflict, got %v", err)
	}
	if _, err := s.GetFavorite("f1"); err != nil {
		t.Fatalf("get: %v", err)
	}
	if n := len(s.ListFavorites()); n != 1 {
		t.Fatalf("list len = %d", n)
	}
	if err := s.DeleteFavorite("f1"); err != nil {
		t.Fatalf("delete: %v", err)
	}
	if _, err := s.GetFavorite("f1"); err != ErrNotFound {
		t.Fatalf("expect not found, got %v", err)
	}
}

func TestQuizCRUD(t *testing.T) {
	s := newTestStore()
	q := &model.Quiz{ID: "q1", CourseID: "course1", Title: "期末测验", PassScore: 60, Questions: []model.Question{
		{Content: "1+1=?", Options: []string{"1", "2"}, Answer: 1, Score: 10},
	}}
	if err := s.CreateQuiz(q); err != nil {
		t.Fatalf("create: %v", err)
	}
	if err := s.CreateQuiz(&model.Quiz{ID: "q2", CourseID: "course1", Title: "期末测验"}); err != ErrConflict {
		t.Fatalf("expect conflict by title, got %v", err)
	}
	if _, err := s.GetQuiz("q1"); err != nil {
		t.Fatalf("get: %v", err)
	}
	if got := s.ListQuizzesByCourse("course1"); len(got) != 1 {
		t.Fatalf("by course len = %d", len(got))
	}
	if err := s.DeleteQuiz("q1"); err != nil {
		t.Fatalf("delete: %v", err)
	}
}
