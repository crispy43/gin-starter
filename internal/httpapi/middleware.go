package httpapi

import (
	"crypto/rand"
	"log/slog"
	"net/http"
	"runtime/debug"
	"time"

	"github.com/gin-gonic/gin"
)

const requestIDHeader = "X-Request-ID"

func accessLog(log *slog.Logger) gin.HandlerFunc {
	return func(c *gin.Context) {
		start := time.Now()
		id := rand.Text()
		c.Header(requestIDHeader, id)
		c.Next()

		// Use the route pattern, never a raw URL, query string or request body.
		log.Info("request",
			"request_id", id, "method", c.Request.Method, "route", c.FullPath(),
			"status", c.Writer.Status(), "duration_ms", time.Since(start).Milliseconds())
	}
}

func recoverPanics(log *slog.Logger) gin.HandlerFunc {
	return gin.CustomRecoveryWithWriter(nil, func(c *gin.Context, _ any) {
		log.Error("handler panic", "request_id", c.Writer.Header().Get(requestIDHeader),
			"stack", string(debug.Stack()))
		if c.Writer.Written() {
			c.Abort()
			return
		}
		fail(c, http.StatusInternalServerError, "INTERNAL_ERROR", "요청을 처리하지 못했습니다.")
	})
}
