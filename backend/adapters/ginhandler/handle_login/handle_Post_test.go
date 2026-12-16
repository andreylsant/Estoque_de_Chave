package handlelogin

import (
	"bytes"
	"github.com/gin-gonic/gin"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestPostLoginRejectsInvalidJSON(t *testing.T) {
	gin.SetMode(gin.TestMode)
	rec := httptest.NewRecorder()
	ctx, router := gin.CreateTestContext(rec)
	handler := HandleLogin{}
	router.POST("/cadastro", handler.Post_Login)
	req := httptest.NewRequest(http.MethodPost, "/cadastro", bytes.NewBufferString("{"))
	req.Header.Set("Content-Type", "application/json")
	ctx.Request = req
	router.ServeHTTP(rec, req)
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("status=%d, esperado=%d", rec.Code, http.StatusBadRequest)
	}
}
