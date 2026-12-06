package handler_test

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"

	"github.com/Neetparty/All-The-Go/internal/handler"
	"github.com/Neetparty/All-The-Go/internal/repository"
	"github.com/Neetparty/All-The-Go/internal/service"
)

func TestOrderHandlerListOrder(t *testing.T) {
	// The order repository currently reads in-memory data, so no pool is needed.
	repo := repository.NewOrderRepository(nil)
	orderHandler := handler.NewHandler(service.NewOrderService(repo))
	api := gin.New()
	api.GET("/orders", orderHandler.ListOrder)

	response := httptest.NewRecorder()
	request := httptest.NewRequest(http.MethodGet, "/orders", nil)
	api.ServeHTTP(response, request)

	if response.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d; body = %s", response.Code, http.StatusOK, response.Body)
	}
	if contentType := response.Header().Get("Content-Type"); contentType != "application/json; charset=utf-8" {
		t.Fatalf("unexpected Content-Type: %q", contentType)
	}

	var orders []struct {
		ID         int   `json:"id"`
		TotalPrice int64 `json:"total_price"`
		Items      []struct {
			Name     string `json:"name"`
			Price    int64  `json:"price"`
			Quantity int    `json:"quantity"`
		} `json:"items"`
	}
	if err := json.Unmarshal(response.Body.Bytes(), &orders); err != nil {
		t.Fatalf("decode orders: %v", err)
	}
	if len(orders) != 5 {
		t.Fatalf("got %d orders, want 5", len(orders))
	}
	first := orders[0]
	if first.ID != 1 || first.TotalPrice != 25300 || len(first.Items) != 2 {
		t.Fatalf("unexpected first order: %+v", first)
	}
	item := first.Items[0]
	if item.Name != "Notebook" || item.Price != 8900 || item.Quantity != 2 {
		t.Fatalf("unexpected first item: %+v", item)
	}
}
