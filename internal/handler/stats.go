package handler

import (
	"net/http"
	"strconv"

	"edu/pkg/httpx"
)

func (s *Server) registerStatsRoutes(mux *http.ServeMux) {
	mux.HandleFunc("GET /api/stats/courses", s.courseStats)
	mux.HandleFunc("GET /api/stats/enrollments", s.enrollmentStats)
	mux.HandleFunc("GET /api/stats/popular", s.popularCourses)
	mux.HandleFunc("GET /api/stats/instructors", s.instructorStats)
	mux.HandleFunc("GET /api/stats/learning", s.learningStats)
}

func (s *Server) courseStats(w http.ResponseWriter, r *http.Request) {
	stats, err := s.svc.CourseStats()
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, stats)
}

func (s *Server) enrollmentStats(w http.ResponseWriter, r *http.Request) {
	stats, err := s.svc.EnrollmentStats()
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, stats)
}

func (s *Server) popularCourses(w http.ResponseWriter, r *http.Request) {
	n := 10
	if v := r.URL.Query().Get("n"); v != "" {
		if parsed, err := strconv.Atoi(v); err == nil && parsed > 0 {
			n = parsed
		}
	}
	items, err := s.svc.PopularCourses(n)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, items)
}

func (s *Server) instructorStats(w http.ResponseWriter, r *http.Request) {
	stats, err := s.svc.ListInstructorStats()
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, stats)
}

func (s *Server) learningStats(w http.ResponseWriter, r *http.Request) {
	stats, err := s.svc.LearningStats()
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, stats)
}
