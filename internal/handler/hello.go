package handler

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

// Hello ตอบข้อความ Hello World เป็น JSON
func Hello(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{"message": "Hello World"})
}
