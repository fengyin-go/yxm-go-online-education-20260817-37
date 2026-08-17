package handler

import (
	"net/http"

	"edu/internal/model"
	"edu/pkg/httpx"
)

func (s *Server) registerChapterRoutes(mux *http.ServeMux) {
	mux.HandleFunc("POST /api/courses/{id}/chapters", s.addChapter)
	mux.HandleFunc("GET /api/chapters", s.listChapters)
	mux.HandleFunc("GET /api/chapters/{id}", s.getChapter)
	mux.HandleFunc("PUT /api/chapters/{id}", s.updateChapter)
	mux.HandleFunc("DELETE /api/chapters/{id}", s.deleteChapter)
}

type chapterRequest struct {
	Title    string `json:"title"`
	Order    int    `json:"order"`
	Duration int    `json:"duration"`
}

func (s *Server) addChapter(w http.ResponseWriter, r *http.Request) {
	var req chapterRequest
	if err := httpx.Decode(r, &req); err != nil {
		httpx.BadRequest(w, "请求体解析失败: "+err.Error())
		return
	}
	ch, err := s.svc.AddChapter(r.PathValue("id"), model.Chapter{
		Title: req.Title, Order: req.Order, Duration: req.Duration,
	})
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.Created(w, ch)
}

func (s *Server) listChapters(w http.ResponseWriter, r *http.Request) {
	chapters, err := s.svc.ListChapters(r.URL.Query().Get("course_id"))
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, chapters)
}

func (s *Server) getChapter(w http.ResponseWriter, r *http.Request) {
	ch, err := s.svc.GetChapter(r.PathValue("id"))
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, ch)
}

func (s *Server) updateChapter(w http.ResponseWriter, r *http.Request) {
	var req chapterRequest
	if err := httpx.Decode(r, &req); err != nil {
		httpx.BadRequest(w, "请求体解析失败: "+err.Error())
		return
	}
	ch, err := s.svc.UpdateChapter(r.PathValue("id"), model.Chapter{
		Title: req.Title, Order: req.Order, Duration: req.Duration,
	})
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, ch)
}

func (s *Server) deleteChapter(w http.ResponseWriter, r *http.Request) {
	if err := s.svc.DeleteChapter(r.PathValue("id")); err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.NoContent(w)
}
