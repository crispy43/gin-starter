package httpapi

import (
	"bytes"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"
)

func TestRecoveryAndRequestLog(t *testing.T) {
	var logs bytes.Buffer
	router := New(slog.New(slog.NewJSONHandler(&logs, nil)))
	router.POST("/panic/:id", func(c *gin.Context) {
		panic("private detail")
	})
	req := httptest.NewRequest(http.MethodPost, "/panic/private-id?q=private-query", strings.NewReader("private-body"))
	req.Header.Set("Authorization", "Bearer private-token")
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)

	if rec.Code != 500 || !strings.Contains(rec.Body.String(), "INTERNAL_ERROR") {
		t.Fatalf("unexpected response: %d %s", rec.Code, rec.Body)
	}
	if strings.Contains(rec.Body.String(), "private") || strings.Contains(logs.String(), "private-") || strings.Contains(logs.String(), "private detail") {
		t.Error("sensitive data exposed in response or logs")
	}
	id := rec.Header().Get("X-Request-ID")
	if id == "" || !strings.Contains(logs.String(), id) || !strings.Contains(logs.String(), "/panic/:id") {
		t.Error("expected the request ID and route pattern in logs")
	}
}
