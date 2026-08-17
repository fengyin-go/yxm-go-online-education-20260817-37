package handler

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"edu/internal/config"
	"edu/internal/service"
	"edu/internal/store"
	"edu/pkg/logger"
)

func TestErrorClassificationSurvivesServiceBoundaries(t *testing.T) {
	svc := service.New(store.NewMemoryStore(), logger.NewLevel(logger.LevelError), &config.Config{MaxPageSize: 100})
	server := NewServer(svc, logger.NewLevel(logger.LevelError), &config.Config{MaxPageSize: 100})

	missing := httptest.NewRecorder()
	server.Routes().ServeHTTP(missing, httptest.NewRequest(http.MethodGet, "/api/courses/missing", nil))
	if missing.Code != http.StatusNotFound {
		t.Fatalf("missing course status = %d, want %d", missing.Code, http.StatusNotFound)
	}
}
