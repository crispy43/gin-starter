// Package httpapi defines the Gin routes and their HTTP contracts.
package httpapi

import (
	"log/slog"
	"net/http"

	"github.com/gin-gonic/gin"

	"example.com/gin-starter/internal/sr"
)

func New(log *slog.Logger) *gin.Engine {
	router := gin.New()
	if err := router.SetTrustedProxies(nil); err != nil {
		panic(err)
	}

	router.HandleMethodNotAllowed = true
	router.Use(accessLog(log), recoverPanics(log))
	router.NoRoute(func(c *gin.Context) {
		fail(c, http.StatusNotFound, "NOT_FOUND", "경로를 찾을 수 없습니다.")
	})
	router.NoMethod(func(c *gin.Context) {
		fail(c, http.StatusMethodNotAllowed, "METHOD_NOT_ALLOWED", "허용하지 않는 요청 방식입니다.")
	})

	handler := srHandler{service: sr.New()}
	api := router.Group("/api")
	api.GET("/health", healthCheck)
	api.GET("/sr/:id", handler.get)
	api.POST("/sr", handler.create)
	return router
}

func healthCheck(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{"status": "ok", "message": "Gin Server is running"})
}

func fail(c *gin.Context, status int, code, message string) {
	c.AbortWithStatusJSON(status, gin.H{
		"error": gin.H{"code": code, "message": message},
	})
}
