package handler

import (
	"net/http"

	"github.com/Neetparty/All-The-Go/internal/dto"
	"github.com/Neetparty/All-The-Go/internal/service"
	"github.com/gin-gonic/gin"
)

type OrderHandler struct {
	orderService *service.OrderService
}

func NewHandler(service *service.OrderService) OrderHandler {
	return OrderHandler{orderService: service}
}

// Hello ตอบข้อความ Hello World เป็น JSON
func (s *OrderHandler) ListOrder(c *gin.Context) {
	orders := s.orderService.ListOrder(c.Request.Context(), dto.Filter{})
	c.JSON(http.StatusOK, orders)
}
