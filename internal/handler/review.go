package handler

import (
	"net/http"
	"strconv"
	"strings"

	"edu/internal/model"
	"edu/pkg/httpx"
)

func (s *Server) registerReviewRoutes(mux *http.ServeMux) {
	mux.HandleFunc("POST /api/reviews", s.createReview)
	mux.HandleFunc("GET /api/reviews", s.listReviews)
	mux.HandleFunc("GET /api/reviews/{id}", s.getReview)
	mux.HandleFunc("DELETE /api/reviews/{id}", s.deleteReview)
}

type reviewRequest struct {
	CourseID string `json:"course_id"`
	UserID   string `json:"user_id"`
	Rating   int    `json:"rating"`
	Content  string `json:"content"`
}

func (s *Server) createReview(w http.ResponseWriter, r *http.Request) {
	var req reviewRequest
	if err := httpx.Decode(r, &req); err != nil {
		httpx.BadRequest(w, "请求体解析失败: "+err.Error())
		return
	}
	req.CourseID = strings.TrimSpace(req.CourseID)
	req.UserID = strings.TrimSpace(req.UserID)
	rv, err := s.svc.CreateReview(model.Review{
		CourseID: req.CourseID, UserID: req.UserID, Rating: req.Rating, Content: req.Content,
	})
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.Created(w, rv)
}

func (s *Server) listReviews(w http.ResponseWriter, r *http.Request) {
	pp := httpx.ParsePagination(r, 20, s.maxPageSize())
	filter := model.ReviewFilter{
		CourseID: r.URL.Query().Get("course_id"),
		UserID:   r.URL.Query().Get("user_id"),
	}
	if v := r.URL.Query().Get("rating"); v != "" {
		if n, err := strconv.Atoi(v); err == nil {
			filter.Rating = n
		}
	}
	items, total, err := s.svc.ListReviews(filter, pp.Page, pp.Size)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, httpx.PageResult{
		Items:      items,
		Pagination: httpx.Pagination{Page: pp.Page, Size: pp.Size, Total: total},
	})
}

func (s *Server) getReview(w http.ResponseWriter, r *http.Request) {
	rv, err := s.svc.GetReview(r.PathValue("id"))
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, rv)
}

func (s *Server) deleteReview(w http.ResponseWriter, r *http.Request) {
	if err := s.svc.DeleteReview(r.PathValue("id")); err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.NoContent(w)
}
