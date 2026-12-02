package router_test

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/Neetparty/All-The-Go/internal/router"
)

// TestHelloWorld ตรวจ HTTP contract ผ่าน Gin router จริง
func TestHelloWorld(t *testing.T) {
	api := router.New()
	w := httptest.NewRecorder()
	api.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/", nil))
	if w.Code != http.StatusOK || w.Header().Get("Content-Type") != "application/json; charset=utf-8" {
		t.Fatalf("status=%d headers=%v", w.Code, w.Header())
	}
	var body map[string]string
	if err := json.Unmarshal(w.Body.Bytes(), &body); err != nil {
		t.Fatal(err)
	}
	if len(body) != 1 || body["message"] != "Hello World" {
		t.Fatalf("body=%s", w.Body.String())
	}
	if routes := api.Routes(); len(routes) != 1 || routes[0].Method != http.MethodGet || routes[0].Path != "/" {
		t.Fatalf("unexpected routes: %v", routes)
	}
}
