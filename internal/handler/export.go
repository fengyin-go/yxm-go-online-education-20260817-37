package handler

import (
	"net/http"

	"edu/internal/service"
	"edu/pkg/httpx"
)

func (s *Server) registerExportRoutes(mux *http.ServeMux) {
	mux.HandleFunc("GET /api/export/courses", s.exportCourses)
	mux.HandleFunc("GET /api/export/enrollments", s.exportEnrollments)
	mux.HandleFunc("POST /api/import/courses", s.importCourses)
}

func (s *Server) exportCourses(w http.ResponseWriter, r *http.Request) {
	items, err := s.svc.ExportCourses()
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, items)
}

func (s *Server) exportEnrollments(w http.ResponseWriter, r *http.Request) {
	items, err := s.svc.ExportEnrollments()
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, items)
}

func (s *Server) importCourses(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Courses []service.CourseImportItem `json:"courses"`
	}
	if err := httpx.Decode(r, &req); err != nil {
		httpx.BadRequest(w, "请求体解析失败: "+err.Error())
		return
	}
	result, err := s.svc.ImportCourses(req.Courses)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, result)
}
