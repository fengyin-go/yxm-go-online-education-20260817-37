package handler

import (
	"net/http"

	"edu/internal/model"
	"edu/pkg/httpx"
)

func (s *Server) registerQuizRoutes(mux *http.ServeMux) {
	mux.HandleFunc("POST /api/quizzes", s.createQuiz)
	mux.HandleFunc("GET /api/quizzes", s.listQuizzes)
	mux.HandleFunc("GET /api/quizzes/{id}", s.getQuiz)
	mux.HandleFunc("DELETE /api/quizzes/{id}", s.deleteQuiz)
	mux.HandleFunc("POST /api/quizzes/{id}/submit", s.submitQuiz)
}

type quizRequest struct {
	Title     string           `json:"title"`
	CourseID  string           `json:"course_id"`
	PassScore int              `json:"pass_score"`
	Questions []model.Question `json:"questions"`
}

func (s *Server) createQuiz(w http.ResponseWriter, r *http.Request) {
	var req quizRequest
	if err := httpx.Decode(r, &req); err != nil {
		httpx.BadRequest(w, "请求体解析失败: "+err.Error())
		return
	}
	q, err := s.svc.CreateQuiz(model.Quiz{
		CourseID:  req.CourseID,
		Title:     req.Title,
		PassScore: req.PassScore,
		Questions: model.CloneQuestions(req.Questions),
	})
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.Created(w, q)
}

func (s *Server) listQuizzes(w http.ResponseWriter, r *http.Request) {
	pp := httpx.ParsePagination(r, 20, s.maxPageSize())
	items, total, err := s.svc.ListQuizzes(r.URL.Query().Get("course_id"), pp.Page, pp.Size)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, httpx.PageResult{
		Items:      items,
		Pagination: httpx.Pagination{Page: pp.Page, Size: pp.Size, Total: total},
	})
}

func (s *Server) getQuiz(w http.ResponseWriter, r *http.Request) {
	q, err := s.svc.GetQuiz(r.PathValue("id"))
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, q)
}

func (s *Server) deleteQuiz(w http.ResponseWriter, r *http.Request) {
	if err := s.svc.DeleteQuiz(r.PathValue("id")); err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.NoContent(w)
}

type submitQuizRequest struct {
	UserID  string `json:"user_id"`
	Answers []int  `json:"answers"`
}

func (s *Server) submitQuiz(w http.ResponseWriter, r *http.Request) {
	var req submitQuizRequest
	if err := httpx.Decode(r, &req); err != nil {
		httpx.BadRequest(w, "请求体解析失败: "+err.Error())
		return
	}
	result, err := s.svc.SubmitQuiz(r.PathValue("id"), req.UserID, req.Answers)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, result)
}
