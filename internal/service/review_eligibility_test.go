package service

import (
	"testing"

	"edu/internal/model"
)

func TestReviewRequiresConfirmedEnrollment(t *testing.T) {
	s, course := setupCourse(t)
	if _, err := s.Enroll(course.ID, "u-review"); err != nil {
		t.Fatalf("enroll: %v", err)
	}

	if _, err := s.CreateReview(model.Review{CourseID: course.ID, UserID: "u-review", Rating: 5}); err == nil {
		t.Fatalf("pending enrollment should not be allowed to review")
	}
}
