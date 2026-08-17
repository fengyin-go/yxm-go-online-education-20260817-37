package handler

import (
	"net/http"

	"edu/internal/model"
	"edu/pkg/httpx"
)

func (s *Server) registerEnrollmentRoutes(mux *http.ServeMux) {
	mux.HandleFunc("POST /api/enrollments", s.enroll)
	mux.HandleFunc("GET /api/enrollments", s.listEnrollments)
	mux.HandleFunc("GET /api/enrollments/{id}", s.getEnrollment)
	mux.HandleFunc("POST /api/enrollments/{id}/confirm", s.confirmEnrollment)
	mux.HandleFunc("POST /api/enrollments/{id}/complete", s.completeEnrollment)
	mux.HandleFunc("POST /api/enrollments/{id}/cancel", s.cancelEnrollment)
}

type enrollRequest struct {
	CourseID string `json:"course_id"`
	UserID   string `json:"user_id"`
}

func (s *Server) enroll(w http.ResponseWriter, r *http.Request) {
	var req enrollRequest
	if err := httpx.Decode(r, &req); err != nil {
		httpx.BadRequest(w, "请求体解析失败: "+err.Error())
		return
	}
	e, err := s.svc.Enroll(req.CourseID, req.UserID)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.Created(w, e)
}

func (s *Server) listEnrollments(w http.ResponseWriter, r *http.Request) {
	pp := httpx.ParsePagination(r, 20, s.maxPageSize())
	filter := model.EnrollmentFilter{
		UserID:   r.URL.Query().Get("user_id"),
		CourseID: r.URL.Query().Get("course_id"),
		Status:   r.URL.Query().Get("status"),
	}
	items, total, err := s.svc.ListEnrollments(filter, pp.Page, pp.Size)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, httpx.PageResult{
		Items:      items,
		Pagination: httpx.Pagination{Page: pp.Page, Size: pp.Size, Total: total},
	})
}

func (s *Server) getEnrollment(w http.ResponseWriter, r *http.Request) {
	e, err := s.svc.GetEnrollment(r.PathValue("id"))
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, e)
}

func (s *Server) confirmEnrollment(w http.ResponseWriter, r *http.Request) {
	e, err := s.svc.ConfirmEnrollment(r.PathValue("id"))
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, e)
}

func (s *Server) completeEnrollment(w http.ResponseWriter, r *http.Request) {
	e, err := s.svc.CompleteEnrollment(r.PathValue("id"))
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, e)
}

func (s *Server) cancelEnrollment(w http.ResponseWriter, r *http.Request) {
	e, err := s.svc.CancelEnrollment(r.PathValue("id"))
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, e)
}
