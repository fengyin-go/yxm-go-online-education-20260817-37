package handler

import (
	"net/http"
	"testing"

	"edu/internal/model"
)

func TestHTTPProgressAtHundredCompletesEnrollment(t *testing.T) {
	s := newTestServer(nil)
	course := setupPublishedCourse(t, s)

	_, resp := doRequest(s, http.MethodPost, "/api/enrollments", map[string]string{"course_id": course.ID, "user_id": "u-progress"})
	var e model.Enrollment
	decodeData(t, resp, &e)
	doRequest(s, http.MethodPost, "/api/enrollments/"+e.ID+"/confirm", nil)

	_, resp = doRequest(s, http.MethodGet, "/api/courses/"+course.ID+"/chapters", nil)
	var chapters []model.Chapter
	decodeData(t, resp, &chapters)
	chapterIDs := []string{
		chapters[0].ID,
		chapters[1].ID,
	}

	for _, chapterID := range chapterIDs {
		_, resp = doRequest(s, http.MethodPost, "/api/progress", map[string]string{
			"enrollment_id": e.ID,
			"chapter_id":    chapterID,
			"user_id":       "u-progress",
		})
		var p model.Progress
		decodeData(t, resp, &p)
		doRequest(s, http.MethodPut, "/api/progress/"+p.ID, map[string]int{"percent": 100})
	}

	_, resp = doRequest(s, http.MethodGet, "/api/enrollments/"+e.ID, nil)
	decodeData(t, resp, &e)
	if e.Status != model.EnrollmentCompleted {
		t.Fatalf("enrollment status = %s, want %s", e.Status, model.EnrollmentCompleted)
	}
}
