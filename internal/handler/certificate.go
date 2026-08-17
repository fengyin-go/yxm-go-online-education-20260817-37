package handler

import (
	"net/http"

	"edu/internal/model"
	"edu/pkg/httpx"
)

func (s *Server) registerCertificateRoutes(mux *http.ServeMux) {
	mux.HandleFunc("GET /api/certificates", s.listCertificates)
	mux.HandleFunc("GET /api/certificates/{id}", s.getCertificate)
}

func (s *Server) listCertificates(w http.ResponseWriter, r *http.Request) {
	pp := httpx.ParsePagination(r, 20, s.maxPageSize())
	filter := model.CertificateFilter{
		UserID:   r.URL.Query().Get("user_id"),
		CourseID: r.URL.Query().Get("course_id"),
	}
	items, total, err := s.svc.ListCertificates(filter, pp.Page, pp.Size)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, httpx.PageResult{
		Items:      items,
		Pagination: httpx.Pagination{Page: pp.Page, Size: pp.Size, Total: total},
	})
}

func (s *Server) getCertificate(w http.ResponseWriter, r *http.Request) {
	c, err := s.svc.GetCertificate(r.PathValue("id"))
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, c)
}
