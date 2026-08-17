package handler

import (
	"net/http"

	"edu/pkg/httpx"
)

func (s *Server) registerOverviewRoutes(mux *http.ServeMux) {
	mux.HandleFunc("GET /api/courses/{id}/detail", s.courseDetail)
	mux.HandleFunc("GET /api/search/courses", s.searchCourses)
	mux.HandleFunc("GET /api/users/{id}/dashboard", s.userDashboard)
}

func (s *Server) courseDetail(w http.ResponseWriter, r *http.Request) {
	detail, err := s.svc.GetCourseDetail(r.PathValue("id"))
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, detail)
}

func (s *Server) searchCourses(w http.ResponseWriter, r *http.Request) {
	pp := httpx.ParsePagination(r, 20, s.maxPageSize())
	items, total, err := s.svc.SearchCourses(r.URL.Query().Get("q"), pp.Page, pp.Size)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, httpx.PageResult{
		Items:      items,
		Pagination: httpx.Pagination{Page: pp.Page, Size: pp.Size, Total: total},
	})
}

func (s *Server) userDashboard(w http.ResponseWriter, r *http.Request) {
	dash, err := s.svc.GetUserDashboard(r.PathValue("id"))
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, dash)
}
