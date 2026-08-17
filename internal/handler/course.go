package handler

import (
	"net/http"
	"strconv"

	"edu/internal/model"
	"edu/pkg/httpx"
)

func (s *Server) registerCourseRoutes(mux *http.ServeMux) {
	mux.HandleFunc("POST /api/courses", s.createCourse)
	mux.HandleFunc("GET /api/courses", s.listCourses)
	mux.HandleFunc("GET /api/courses/{id}", s.getCourse)
	mux.HandleFunc("PUT /api/courses/{id}", s.updateCourse)
	mux.HandleFunc("DELETE /api/courses/{id}", s.deleteCourse)
	mux.HandleFunc("POST /api/courses/{id}/publish", s.publishCourse)
	mux.HandleFunc("POST /api/courses/{id}/offline", s.offlineCourse)
	mux.HandleFunc("GET /api/courses/{id}/chapters", s.listCourseChapters)
	mux.HandleFunc("GET /api/courses/{id}/rating", s.courseRating)
}

type courseRequest struct {
	Title        string `json:"title"`
	Description  string `json:"description"`
	CategoryID   string `json:"category_id"`
	InstructorID string `json:"instructor_id"`
	Price        int64  `json:"price"`
	Level        string `json:"level"`
}

func (s *Server) createCourse(w http.ResponseWriter, r *http.Request) {
	var req courseRequest
	if err := httpx.Decode(r, &req); err != nil {
		httpx.BadRequest(w, "请求体解析失败: "+err.Error())
		return
	}
	c, err := s.svc.CreateCourse(model.Course{
		Title: req.Title, Description: req.Description, CategoryID: req.CategoryID,
		InstructorID: req.InstructorID, Price: req.Price, Level: req.Level,
	})
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.Created(w, c)
}

func (s *Server) listCourses(w http.ResponseWriter, r *http.Request) {
	pp := httpx.ParsePagination(r, 20, s.maxPageSize())
	filter := model.CourseFilter{
		CategoryID: r.URL.Query().Get("category_id"),
		Level:      r.URL.Query().Get("level"),
		Status:     r.URL.Query().Get("status"),
		Keyword:    r.URL.Query().Get("keyword"),
	}
	if v := r.URL.Query().Get("min_price"); v != "" {
		if n, err := strconv.ParseInt(v, 10, 64); err == nil {
			filter.MinPrice = &n
		}
	}
	if v := r.URL.Query().Get("max_price"); v != "" {
		if n, err := strconv.ParseInt(v, 10, 64); err == nil {
			filter.MaxPrice = &n
		}
	}
	items, total, err := s.svc.ListCourses(filter, pp.Page, pp.Size)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, httpx.PageResult{
		Items:      items,
		Pagination: httpx.Pagination{Page: pp.Page, Size: pp.Size, Total: total},
	})
}

func (s *Server) getCourse(w http.ResponseWriter, r *http.Request) {
	c, err := s.svc.GetCourse(r.PathValue("id"))
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, c)
}

func (s *Server) updateCourse(w http.ResponseWriter, r *http.Request) {
	var req courseRequest
	if err := httpx.Decode(r, &req); err != nil {
		httpx.BadRequest(w, "请求体解析失败: "+err.Error())
		return
	}
	c, err := s.svc.UpdateCourse(r.PathValue("id"), model.Course{
		Title: req.Title, Description: req.Description, CategoryID: req.CategoryID,
		InstructorID: req.InstructorID, Price: req.Price, Level: req.Level,
	})
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, c)
}

func (s *Server) deleteCourse(w http.ResponseWriter, r *http.Request) {
	if err := s.svc.DeleteCourse(r.PathValue("id")); err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.NoContent(w)
}

func (s *Server) publishCourse(w http.ResponseWriter, r *http.Request) {
	c, err := s.svc.PublishCourse(r.PathValue("id"))
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, c)
}

func (s *Server) offlineCourse(w http.ResponseWriter, r *http.Request) {
	c, err := s.svc.OfflineCourse(r.PathValue("id"))
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, c)
}

func (s *Server) listCourseChapters(w http.ResponseWriter, r *http.Request) {
	chapters, err := s.svc.CourseChapters(r.PathValue("id"))
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, chapters)
}

func (s *Server) courseRating(w http.ResponseWriter, r *http.Request) {
	rating, count, err := s.svc.CourseRating(r.PathValue("id"))
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, map[string]interface{}{"course_id": r.PathValue("id"), "rating": rating, "count": count})
}
