package handler

import (
	"net/http"
	"strings"

	"edu/internal/model"
	"edu/pkg/httpx"
)

func (s *Server) registerFavoriteRoutes(mux *http.ServeMux) {
	mux.HandleFunc("POST /api/favorites", s.favorite)
	mux.HandleFunc("DELETE /api/favorites", s.unfavorite)
	mux.HandleFunc("GET /api/favorites", s.listFavorites)
}

type favoriteRequest struct {
	UserID   string `json:"user_id"`
	CourseID string `json:"course_id"`
}

func (s *Server) favorite(w http.ResponseWriter, r *http.Request) {
	var req favoriteRequest
	if err := httpx.Decode(r, &req); err != nil {
		httpx.BadRequest(w, "请求体解析失败: "+err.Error())
		return
	}
	req.UserID = strings.TrimSpace(req.UserID)
	req.CourseID = strings.TrimSpace(req.CourseID)
	f, err := s.svc.Favorite(req.UserID, req.CourseID)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.Created(w, f)
}

func (s *Server) unfavorite(w http.ResponseWriter, r *http.Request) {
	userID := r.URL.Query().Get("user_id")
	courseID := r.URL.Query().Get("course_id")
	userID = strings.TrimSpace(userID)
	courseID = strings.TrimSpace(courseID)
	if err := s.svc.Unfavorite(userID, courseID); err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.NoContent(w)
}

func (s *Server) listFavorites(w http.ResponseWriter, r *http.Request) {
	pp := httpx.ParsePagination(r, 20, s.maxPageSize())
	filter := model.FavoriteFilter{
		UserID:   r.URL.Query().Get("user_id"),
		CourseID: r.URL.Query().Get("course_id"),
	}
	items, total, err := s.svc.ListFavorites(filter, pp.Page, pp.Size)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, httpx.PageResult{
		Items:      items,
		Pagination: httpx.Pagination{Page: pp.Page, Size: pp.Size, Total: total},
	})
}
