package ginhandler

import (
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
)

func TestRequestContextAddsDeadline(t *testing.T) {
	gin.SetMode(gin.TestMode)
	rec := httptest.NewRecorder()
	router := gin.New()
	router.Use(RequestContext(time.Second))
	router.GET("/teste", func(c *gin.Context) {
		if _, ok := c.Request.Context().Deadline(); !ok {
			t.Fatal("requisição não recebeu deadline")
		}
		c.Status(http.StatusNoContent)
	})

	router.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/teste", nil))
	if rec.Code != http.StatusNoContent {
		t.Fatalf("status=%d, esperado=%d", rec.Code, http.StatusNoContent)
	}
}
