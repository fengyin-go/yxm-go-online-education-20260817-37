package model

import (
	"testing"
	"time"
)

func TestCategoryValidate(t *testing.T) {
	if err := (&Category{Name: "编程"}).Validate(); err != nil {
		t.Fatalf("valid: %v", err)
	}
	if err := (&Category{Name: " "}).Validate(); err == nil {
		t.Fatalf("expect error for empty name")
	}
}

func TestInstructorValidate(t *testing.T) {
	i := &Instructor{Name: "王老师", Email: "w@x.com"}
	if err := i.Validate(); err != nil {
		t.Fatalf("valid: %v", err)
	}
	i.Email = ""
	if err := i.Validate(); err == nil {
		t.Fatalf("expect error for empty email")
	}
}

func TestInstructorFilter(t *testing.T) {
	i := &Instructor{Name: "王老师", Email: "w@x.com", Specialty: "Go"}
	if !(InstructorFilter{Specialty: "Go"}).Match(i) {
		t.Fatalf("expect match by specialty")
	}
	if (InstructorFilter{Specialty: "Java"}).Match(i) {
		t.Fatalf("expect no match by specialty")
	}
	if !(InstructorFilter{Keyword: "王"}).Match(i) {
		t.Fatalf("expect match by keyword")
	}
}

func TestCourseValidate(t *testing.T) {
	c := &Course{Title: "Go 入门", CategoryID: "c1", InstructorID: "i1"}
	if err := c.Validate(); err != nil {
		t.Fatalf("valid: %v", err)
	}
	if c.Status != CourseDraft {
		t.Fatalf("default status = %s", c.Status)
	}
	if c.Level != LevelBeginner {
		t.Fatalf("default level = %s", c.Level)
	}
	c.Price = -1
	if err := c.Validate(); err == nil {
		t.Fatalf("expect error for negative price")
	}
}

func TestCourseTransitions(t *testing.T) {
	cases := []struct {
		from, to string
		want     bool
	}{
		{CourseDraft, CoursePublished, true},
		{CourseDraft, CourseOffline, true},
		{CoursePublished, CourseOffline, true},
		{CourseOffline, CoursePublished, true},
		{CoursePublished, CourseDraft, false},
		{CourseOffline, CourseDraft, false},
	}
	for _, c := range cases {
		if got := CanTransitionCourse(c.from, c.to); got != c.want {
			t.Fatalf("transition %s->%s = %v, want %v", c.from, c.to, got, c.want)
		}
	}
}

func TestCourseFilter(t *testing.T) {
	c := &Course{Title: "Go 入门", CategoryID: "c1", Level: LevelBeginner, Price: 9900}
	min := int64(5000)
	max := int64(20000)
	if !(CourseFilter{CategoryID: "c1", MinPrice: &min, MaxPrice: &max}).Match(c) {
		t.Fatalf("expect match")
	}
	tooHigh := int64(20000)
	if (CourseFilter{MaxPrice: &tooHigh, MinPrice: &min}).Match(&Course{Price: 30000}) {
		t.Fatalf("expect no match for high price")
	}
	if !(CourseFilter{Keyword: "Go"}).Match(c) {
		t.Fatalf("expect match by keyword")
	}
}

func TestChapterValidate(t *testing.T) {
	ch := &Chapter{CourseID: "course1", Title: "第一章", Order: 1}
	if err := ch.Validate(); err != nil {
		t.Fatalf("valid: %v", err)
	}
	ch.Order = 0
	if err := ch.Validate(); err == nil {
		t.Fatalf("expect error for order < 1")
	}
}

func TestEnrollmentValidateAndTransitions(t *testing.T) {
	e := &Enrollment{CourseID: "course1", UserID: "u1"}
	if err := e.Validate(); err != nil {
		t.Fatalf("valid: %v", err)
	}
	if e.Status != EnrollmentPending {
		t.Fatalf("default status = %s", e.Status)
	}
	e.Amount = -1
	if err := e.Validate(); err == nil {
		t.Fatalf("expect error for negative amount")
	}

	cases := []struct {
		from, to string
		want     bool
	}{
		{EnrollmentPending, EnrollmentEnrolled, true},
		{EnrollmentPending, EnrollmentCanceled, true},
		{EnrollmentEnrolled, EnrollmentCompleted, true},
		{EnrollmentCompleted, EnrollmentEnrolled, false},
		{EnrollmentCanceled, EnrollmentEnrolled, false},
	}
	for _, c := range cases {
		if got := CanTransitionEnrollment(c.from, c.to); got != c.want {
			t.Fatalf("transition %s->%s = %v, want %v", c.from, c.to, got, c.want)
		}
	}
}

func TestEnrollmentFilter(t *testing.T) {
	e := &Enrollment{CourseID: "course1", UserID: "u1", Status: EnrollmentEnrolled}
	if !(EnrollmentFilter{UserID: "u1"}).Match(e) {
		t.Fatalf("expect match by user")
	}
	if (EnrollmentFilter{Status: EnrollmentPending}).Match(e) {
		t.Fatalf("expect no match by status")
	}
}

func TestProgressValidate(t *testing.T) {
	p := &Progress{EnrollmentID: "e1", ChapterID: "ch1", UserID: "u1", Percent: 50}
	if err := p.Validate(); err != nil {
		t.Fatalf("valid: %v", err)
	}
	p.Percent = 150
	if err := p.Validate(); err == nil {
		t.Fatalf("expect error for percent > 100")
	}
	p.Percent = -1
	if err := p.Validate(); err == nil {
		t.Fatalf("expect error for negative percent")
	}
}

func TestReviewValidate(t *testing.T) {
	r := &Review{CourseID: "course1", UserID: "u1", Rating: 5}
	if err := r.Validate(); err != nil {
		t.Fatalf("valid: %v", err)
	}
	r.Rating = 6
	if err := r.Validate(); err == nil {
		t.Fatalf("expect error for rating > 5")
	}
	r.Rating = 0
	if err := r.Validate(); err == nil {
		t.Fatalf("expect error for rating < 1")
	}
}

func TestReviewFilter(t *testing.T) {
	r := &Review{CourseID: "course1", UserID: "u1", Rating: 5}
	if !(ReviewFilter{Rating: 5}).Match(r) {
		t.Fatalf("expect match by rating")
	}
	if (ReviewFilter{Rating: 3}).Match(r) {
		t.Fatalf("expect no match by rating")
	}
}

func TestCertificateValidateAndFilter(t *testing.T) {
	c := &Certificate{EnrollmentID: "e1", CourseID: "course1", UserID: "u1", Code: "CERT-ABC", IssuedAt: time.Now()}
	if err := c.Validate(); err != nil {
		t.Fatalf("valid: %v", err)
	}
	c.Code = ""
	if err := c.Validate(); err == nil {
		t.Fatalf("expect error for empty code")
	}
	if !(CertificateFilter{UserID: "u1"}).Match(c) {
		t.Fatalf("expect match by user")
	}
}

func TestValidationError(t *testing.T) {
	err := NewValidationError("field", "消息")
	if !IsValidationError(err) {
		t.Fatalf("expect validation error")
	}
	if err.Error() != "field: 消息" {
		t.Fatalf("error string = %s", err.Error())
	}
	plain := NewValidationError("", "无字段")
	if plain.Error() != "无字段" {
		t.Fatalf("error string = %s", plain.Error())
	}
}

func TestFavoriteValidateAndFilter(t *testing.T) {
	f := &Favorite{UserID: "u1", CourseID: "course1"}
	if err := f.Validate(); err != nil {
		t.Fatalf("valid: %v", err)
	}
	f.UserID = ""
	if err := f.Validate(); err == nil {
		t.Fatalf("expect error for empty user")
	}
	if !(FavoriteFilter{UserID: "u1"}).Match(&Favorite{UserID: "u1", CourseID: "c1"}) {
		t.Fatalf("expect match")
	}
}

func TestQuizValidate(t *testing.T) {
	q := &Quiz{CourseID: "course1", Title: "测验", PassScore: 10, Questions: []Question{
		{Content: "1+1=?", Options: []string{"1", "2"}, Answer: 1, Score: 10},
	}}
	if err := q.Validate(); err != nil {
		t.Fatalf("valid: %v", err)
	}
	if q.TotalScore() != 10 {
		t.Fatalf("total score = %d", q.TotalScore())
	}
	// 无题目 -> 失败
	if err := (&Quiz{CourseID: "course1", Title: "空"}).Validate(); err == nil {
		t.Fatalf("expect error for empty questions")
	}
}

func TestQuestionValidate(t *testing.T) {
	q := &Question{Content: "1+1=?", Options: []string{"1", "2"}, Answer: 1, Score: 10}
	if err := q.Validate(); err != nil {
		t.Fatalf("valid: %v", err)
	}
	q.Answer = 5
	if err := q.Validate(); err == nil {
		t.Fatalf("expect error for out-of-range answer")
	}
}
