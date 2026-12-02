package router

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"github.com/Neetparty/All-The-Go/internal/handler"
	"github.com/Neetparty/All-The-Go/internal/middleware"
)

// New ประกอบ Gin middleware และ Hello World route
func New() *gin.Engine {
	router := gin.New()
	// ไม่เชื่อ X-Forwarded-For จาก client โดยปริยาย; กำหนด proxy จริงเมื่อมีการ deploy
	_ = router.SetTrustedProxies(nil)
	router.HandleMethodNotAllowed = true
	router.Use(gin.Logger(), middleware.Recovery())
	router.NoRoute(func(c *gin.Context) {
		c.JSON(http.StatusNotFound, gin.H{"error": "route not found"})
	})
	router.NoMethod(func(c *gin.Context) {
		c.JSON(http.StatusMethodNotAllowed, gin.H{"error": "method not allowed"})
	})
	router.GET("/", handler.Hello)
	return router
}
