package middleware

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

// Recovery บันทึก panic และส่ง JSON โดยไม่เผยรายละเอียดภายในให้ client
func Recovery() gin.HandlerFunc {
	return gin.CustomRecovery(func(c *gin.Context, _ any) {
		c.AbortWithStatusJSON(http.StatusInternalServerError, gin.H{"error": "internal server error"})
	})
}
