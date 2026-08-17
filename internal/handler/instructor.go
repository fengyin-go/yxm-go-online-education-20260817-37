package handler

import (
	"net/http"

	"edu/internal/model"
	"edu/pkg/httpx"
)

func (s *Server) registerInstructorRoutes(mux *http.ServeMux) {
	mux.HandleFunc("POST /api/instructors", s.createInstructor)
	mux.HandleFunc("GET /api/instructors", s.listInstructors)
	mux.HandleFunc("GET /api/instructors/{id}", s.getInstructor)
	mux.HandleFunc("PUT /api/instructors/{id}", s.updateInstructor)
	mux.HandleFunc("DELETE /api/instructors/{id}", s.deleteInstructor)
}

type instructorRequest struct {
	Name      string `json:"name"`
	Email     string `json:"email"`
	Bio       string `json:"bio"`
	Specialty string `json:"specialty"`
}

func (s *Server) createInstructor(w http.ResponseWriter, r *http.Request) {
	var req instructorRequest
	if err := httpx.Decode(r, &req); err != nil {
		httpx.BadRequest(w, "请求体解析失败: "+err.Error())
		return
	}
	i, err := s.svc.CreateInstructor(model.Instructor{
		Name: req.Name, Email: req.Email, Bio: req.Bio, Specialty: req.Specialty,
	})
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.Created(w, i)
}

func (s *Server) listInstructors(w http.ResponseWriter, r *http.Request) {
	pp := httpx.ParsePagination(r, 20, s.maxPageSize())
	filter := model.InstructorFilter{
		Specialty: r.URL.Query().Get("specialty"),
		Keyword:   r.URL.Query().Get("keyword"),
	}
	items, total, err := s.svc.ListInstructors(filter, pp.Page, pp.Size)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, httpx.PageResult{
		Items:      items,
		Pagination: httpx.Pagination{Page: pp.Page, Size: pp.Size, Total: total},
	})
}

func (s *Server) getInstructor(w http.ResponseWriter, r *http.Request) {
	i, err := s.svc.GetInstructor(r.PathValue("id"))
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, i)
}

func (s *Server) updateInstructor(w http.ResponseWriter, r *http.Request) {
	var req instructorRequest
	if err := httpx.Decode(r, &req); err != nil {
		httpx.BadRequest(w, "请求体解析失败: "+err.Error())
		return
	}
	i, err := s.svc.UpdateInstructor(r.PathValue("id"), model.Instructor{
		Name: req.Name, Email: req.Email, Bio: req.Bio, Specialty: req.Specialty,
	})
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, i)
}

func (s *Server) deleteInstructor(w http.ResponseWriter, r *http.Request) {
	if err := s.svc.DeleteInstructor(r.PathValue("id")); err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.NoContent(w)
}
