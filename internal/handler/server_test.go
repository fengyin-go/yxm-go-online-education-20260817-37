package handler

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"edu/internal/config"
	"edu/internal/model"
	"edu/internal/service"
	"edu/internal/store"
	"edu/pkg/httpx"
	"edu/pkg/logger"
)

func newTestServer(cfg *config.Config) *Server {
	if cfg == nil {
		cfg = &config.Config{MaxPageSize: 100}
	}
	log := logger.NewLevel(logger.LevelError)
	st := store.NewMemoryStore()
	svc := service.New(st, log, cfg)
	return NewServer(svc, log, cfg)
}

func doRequest(s *Server, method, path string, body interface{}) (*httptest.ResponseRecorder, *httpx.Response) {
	var buf bytes.Buffer
	if body != nil {
		_ = json.NewEncoder(&buf).Encode(body)
	}
	req := httptest.NewRequest(method, path, &buf)
	rec := httptest.NewRecorder()
	s.Routes().ServeHTTP(rec, req)
	resp := &httpx.Response{}
	_ = json.Unmarshal(rec.Body.Bytes(), resp)
	return rec, resp
}

func decodeData(t *testing.T, resp *httpx.Response, dst interface{}) {
	t.Helper()
	raw, _ := json.Marshal(resp.Data)
	if err := json.Unmarshal(raw, dst); err != nil {
		t.Fatalf("decode data: %v", err)
	}
}

func setupCategory(t *testing.T, s *Server) *model.Category {
	t.Helper()
	_, resp := doRequest(s, http.MethodPost, "/api/categories", map[string]string{"name": "编程"})
	if resp.Code != 0 {
		t.Fatalf("create category: %s", resp.Message)
	}
	var c model.Category
	decodeData(t, resp, &c)
	return &c
}

func setupInstructor(t *testing.T, s *Server) *model.Instructor {
	t.Helper()
	_, resp := doRequest(s, http.MethodPost, "/api/instructors", map[string]string{"name": "王老师", "email": "w@x.com"})
	if resp.Code != 0 {
		t.Fatalf("create instructor: %s", resp.Message)
	}
	var i model.Instructor
	decodeData(t, resp, &i)
	return &i
}

func setupPublishedCourse(t *testing.T, s *Server) *model.Course {
	t.Helper()
	cat := setupCategory(t, s)
	inst := setupInstructor(t, s)
	_, resp := doRequest(s, http.MethodPost, "/api/courses", map[string]interface{}{
		"title": "Go 入门", "category_id": cat.ID, "instructor_id": inst.ID, "price": 9900,
	})
	if resp.Code != 0 {
		t.Fatalf("create course: %s", resp.Message)
	}
	var c model.Course
	decodeData(t, resp, &c)
	doRequest(s, http.MethodPost, "/api/courses/"+c.ID+"/chapters", map[string]interface{}{"title": "第一章", "order": 1})
	doRequest(s, http.MethodPost, "/api/courses/"+c.ID+"/chapters", map[string]interface{}{"title": "第二章", "order": 2})
	_, resp = doRequest(s, http.MethodPost, "/api/courses/"+c.ID+"/publish", nil)
	decodeData(t, resp, &c)
	return &c
}

func TestCategoryEndpoints(t *testing.T) {
	s := newTestServer(nil)
	c := setupCategory(t, s)

	rec, _ := doRequest(s, http.MethodGet, "/api/categories/"+c.ID, nil)
	if rec.Code != http.StatusOK {
		t.Fatalf("get status = %d", rec.Code)
	}
	// 重复 -> 409
	rec, _ = doRequest(s, http.MethodPost, "/api/categories", map[string]string{"name": "编程"})
	if rec.Code != http.StatusConflict {
		t.Fatalf("duplicate status = %d, want 409", rec.Code)
	}
	// 未找到 -> 404
	rec, _ = doRequest(s, http.MethodGet, "/api/categories/missing", nil)
	if rec.Code != http.StatusNotFound {
		t.Fatalf("missing status = %d, want 404", rec.Code)
	}
	// 非法 JSON -> 400
	rec, _ = doRequest(s, http.MethodPost, "/api/categories", nil)
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("bad request status = %d, want 400", rec.Code)
	}
}

func TestCourseEndpoints(t *testing.T) {
	s := newTestServer(nil)
	c := setupPublishedCourse(t, s)

	// 列表 + 价格过滤
	_, resp := doRequest(s, http.MethodGet, "/api/courses?min_price=5000", nil)
	var page httpx.PageResult
	decodeData(t, resp, &page)
	if page.Pagination.Total != 1 {
		t.Fatalf("filter total = %d", page.Pagination.Total)
	}
	// 章节列表
	rec, _ := doRequest(s, http.MethodGet, "/api/courses/"+c.ID+"/chapters", nil)
	if rec.Code != http.StatusOK {
		t.Fatalf("chapters status = %d", rec.Code)
	}
	// 评分
	rec, _ = doRequest(s, http.MethodGet, "/api/courses/"+c.ID+"/rating", nil)
	if rec.Code != http.StatusOK {
		t.Fatalf("rating status = %d", rec.Code)
	}
}

func TestEnrollmentEndpoints(t *testing.T) {
	s := newTestServer(nil)
	c := setupPublishedCourse(t, s)

	_, resp := doRequest(s, http.MethodPost, "/api/enrollments", map[string]string{"course_id": c.ID, "user_id": "u1"})
	if resp.Code != 0 {
		t.Fatalf("enroll: %s", resp.Message)
	}
	var e model.Enrollment
	decodeData(t, resp, &e)

	rec, _ := doRequest(s, http.MethodPost, "/api/enrollments/"+e.ID+"/confirm", nil)
	if rec.Code != http.StatusOK {
		t.Fatalf("confirm status = %d", rec.Code)
	}
	rec, _ = doRequest(s, http.MethodPost, "/api/enrollments/"+e.ID+"/complete", nil)
	if rec.Code != http.StatusOK {
		t.Fatalf("complete status = %d", rec.Code)
	}

	// 完成后应颁发证书
	_, resp = doRequest(s, http.MethodGet, "/api/certificates?user_id=u1", nil)
	var certPage httpx.PageResult
	decodeData(t, resp, &certPage)
	if certPage.Pagination.Total != 1 {
		t.Fatalf("certificate total = %d, want 1", certPage.Pagination.Total)
	}
}

func TestReviewEndpoints(t *testing.T) {
	s := newTestServer(nil)
	c := setupPublishedCourse(t, s)
	_, resp := doRequest(s, http.MethodPost, "/api/enrollments", map[string]string{"course_id": c.ID, "user_id": "u1"})
	var e model.Enrollment
	decodeData(t, resp, &e)
	doRequest(s, http.MethodPost, "/api/enrollments/"+e.ID+"/confirm", nil)

	rec, _ := doRequest(s, http.MethodPost, "/api/reviews", map[string]interface{}{"course_id": c.ID, "user_id": "u1", "rating": 5})
	if rec.Code != http.StatusCreated {
		t.Fatalf("review status = %d", rec.Code)
	}
	// 无报名用户评价 -> 400
	rec, _ = doRequest(s, http.MethodPost, "/api/reviews", map[string]interface{}{"course_id": c.ID, "user_id": "nobody", "rating": 5})
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("review no enrollment status = %d, want 400", rec.Code)
	}
}

func TestStatsEndpoints(t *testing.T) {
	s := newTestServer(nil)
	setupPublishedCourse(t, s)
	for _, path := range []string{
		"/api/stats/courses", "/api/stats/enrollments", "/api/stats/popular",
		"/api/stats/instructors", "/api/stats/learning",
	} {
		rec, _ := doRequest(s, http.MethodGet, path, nil)
		if rec.Code != http.StatusOK {
			t.Fatalf("%s status = %d", path, rec.Code)
		}
	}
}

func TestExportImportEndpoints(t *testing.T) {
	s := newTestServer(nil)
	setupPublishedCourse(t, s)

	rec, _ := doRequest(s, http.MethodGet, "/api/export/courses", nil)
	if rec.Code != http.StatusOK {
		t.Fatalf("export courses status = %d", rec.Code)
	}
	rec, _ = doRequest(s, http.MethodGet, "/api/export/enrollments", nil)
	if rec.Code != http.StatusOK {
		t.Fatalf("export enrollments status = %d", rec.Code)
	}

	// 导入
	rec, _ = doRequest(s, http.MethodPost, "/api/import/courses", map[string]interface{}{
		"courses": []map[string]interface{}{
			{"title": "Python 入门", "category_name": "编程", "instructor_name": "王老师", "level": "beginner", "price": 8800},
		},
	})
	if rec.Code != http.StatusOK {
		t.Fatalf("import status = %d", rec.Code)
	}
}

func TestAuthMiddleware(t *testing.T) {
	cfg := &config.Config{MaxPageSize: 100, AuthToken: "secret-token"}
	s := newTestServer(cfg)

	// 无 token -> 401
	rec, _ := doRequest(s, http.MethodGet, "/api/categories", nil)
	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("no token status = %d, want 401", rec.Code)
	}
	// 错误 token -> 401
	req := httptest.NewRequest(http.MethodGet, "/api/categories", nil)
	req.Header.Set("Authorization", "Bearer wrong")
	rec = httptest.NewRecorder()
	s.Routes().ServeHTTP(rec, req)
	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("wrong token status = %d, want 401", rec.Code)
	}
	// 正确 token -> 200
	req = httptest.NewRequest(http.MethodGet, "/api/categories", nil)
	req.Header.Set("Authorization", "Bearer secret-token")
	rec = httptest.NewRecorder()
	s.Routes().ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("valid token status = %d, want 200", rec.Code)
	}
}

func TestRateLimitMiddleware(t *testing.T) {
	cfg := &config.Config{MaxPageSize: 100, RateLimit: 2}
	s := newTestServer(cfg)
	h := s.Routes()

	req := httptest.NewRequest(http.MethodGet, "/api/categories", nil)
	req.RemoteAddr = "192.168.1.1:1000"
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("first request status = %d", rec.Code)
	}
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("second request status = %d", rec.Code)
	}
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusTooManyRequests {
		t.Fatalf("third request status = %d, want 429", rec.Code)
	}
}

func TestMalformedJSONAndNotFound(t *testing.T) {
	s := newTestServer(nil)
	req := httptest.NewRequest(http.MethodPost, "/api/categories", strings.NewReader("{bad"))
	rec := httptest.NewRecorder()
	s.Routes().ServeHTTP(rec, req)
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("malformed status = %d, want 400", rec.Code)
	}

	req = httptest.NewRequest(http.MethodGet, "/api/no-such", nil)
	rec = httptest.NewRecorder()
	s.Routes().ServeHTTP(rec, req)
	if rec.Code != http.StatusNotFound {
		t.Fatalf("not found status = %d, want 404", rec.Code)
	}
}

func TestFavoriteEndpoints(t *testing.T) {
	s := newTestServer(nil)
	c := setupPublishedCourse(t, s)

	rec, _ := doRequest(s, http.MethodPost, "/api/favorites", map[string]string{"user_id": "u1", "course_id": c.ID})
	if rec.Code != http.StatusCreated {
		t.Fatalf("favorite status = %d", rec.Code)
	}
	// 重复 -> 409
	rec, _ = doRequest(s, http.MethodPost, "/api/favorites", map[string]string{"user_id": "u1", "course_id": c.ID})
	if rec.Code != http.StatusConflict {
		t.Fatalf("duplicate favorite status = %d", rec.Code)
	}
	// 列表
	rec, _ = doRequest(s, http.MethodGet, "/api/favorites?user_id=u1", nil)
	if rec.Code != http.StatusOK {
		t.Fatalf("list favorites status = %d", rec.Code)
	}
	// 取消
	rec, _ = doRequest(s, http.MethodDelete, "/api/favorites?user_id=u1&course_id="+c.ID, nil)
	if rec.Code != http.StatusNoContent {
		t.Fatalf("unfavorite status = %d", rec.Code)
	}
}

func TestQuizEndpoints(t *testing.T) {
	s := newTestServer(nil)
	c := setupPublishedCourse(t, s)

	_, resp := doRequest(s, http.MethodPost, "/api/quizzes", map[string]interface{}{
		"course_id": c.ID, "title": "期末测验", "pass_score": 60,
		"questions": []map[string]interface{}{
			{"content": "1+1=?", "options": []string{"1", "2"}, "answer": 1, "score": 100},
		},
	})
	if resp.Code != 0 {
		t.Fatalf("create quiz: %s", resp.Message)
	}
	var q model.Quiz
	decodeData(t, resp, &q)

	rec, _ := doRequest(s, http.MethodGet, "/api/quizzes?course_id="+c.ID, nil)
	if rec.Code != http.StatusOK {
		t.Fatalf("list quizzes status = %d", rec.Code)
	}
	rec, _ = doRequest(s, http.MethodPost, "/api/quizzes/"+q.ID+"/submit", map[string]interface{}{
		"user_id": "u1", "answers": []int{1},
	})
	if rec.Code != http.StatusOK {
		t.Fatalf("submit quiz status = %d", rec.Code)
	}
}
