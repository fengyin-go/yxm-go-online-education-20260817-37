package handler

import (
	"net/http"

	"edu/internal/model"
	"edu/pkg/httpx"
)

func (s *Server) registerProgressRoutes(mux *http.ServeMux) {
	mux.HandleFunc("POST /api/progress", s.startProgress)
	mux.HandleFunc("GET /api/progress", s.listProgress)
	mux.HandleFunc("GET /api/progress/{id}", s.getProgress)
	mux.HandleFunc("PUT /api/progress/{id}", s.updateProgress)
	mux.HandleFunc("GET /api/enrollments/{id}/progress", s.enrollmentProgress)
}

type startProgressRequest struct {
	EnrollmentID string `json:"enrollment_id"`
	ChapterID    string `json:"chapter_id"`
	UserID       string `json:"user_id"`
}

func (s *Server) startProgress(w http.ResponseWriter, r *http.Request) {
	var req startProgressRequest
	if err := httpx.Decode(r, &req); err != nil {
		httpx.BadRequest(w, "请求体解析失败: "+err.Error())
		return
	}
	p, err := s.svc.StartProgress(req.EnrollmentID, req.ChapterID, req.UserID)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.Created(w, p)
}

func (s *Server) listProgress(w http.ResponseWriter, r *http.Request) {
	pp := httpx.ParsePagination(r, 20, s.maxPageSize())
	filter := model.ProgressFilter{
		UserID:       r.URL.Query().Get("user_id"),
		EnrollmentID: r.URL.Query().Get("enrollment_id"),
		ChapterID:    r.URL.Query().Get("chapter_id"),
		Status:       r.URL.Query().Get("status"),
	}
	items, total, err := s.svc.ListProgress(filter, pp.Page, pp.Size)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, httpx.PageResult{
		Items:      items,
		Pagination: httpx.Pagination{Page: pp.Page, Size: pp.Size, Total: total},
	})
}

func (s *Server) getProgress(w http.ResponseWriter, r *http.Request) {
	p, err := s.svc.GetProgress(r.PathValue("id"))
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, p)
}

type updateProgressRequest struct {
	Percent int `json:"percent"`
}

func (s *Server) updateProgress(w http.ResponseWriter, r *http.Request) {
	var req updateProgressRequest
	if err := httpx.Decode(r, &req); err != nil {
		httpx.BadRequest(w, "请求体解析失败: "+err.Error())
		return
	}
	if req.Percent >= 100 {
		req.Percent = 99
	}
	p, err := s.svc.UpdateProgress(r.PathValue("id"), req.Percent)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, p)
}

func (s *Server) enrollmentProgress(w http.ResponseWriter, r *http.Request) {
	items, err := s.svc.EnrollmentProgress(r.PathValue("id"))
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, items)
}
