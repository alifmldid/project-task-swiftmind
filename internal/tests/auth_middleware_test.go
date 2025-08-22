package tests

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"projects/internal/middleware"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
)

func TestAuthMissingToken(t *testing.T) {
	gin.SetMode(gin.TestMode)
	r := gin.New()
	r.GET("/secure", middleware.AuthRequired(), func(c *gin.Context) { c.Status(200) })

	req := httptest.NewRequest(http.MethodGet, "/secure", nil)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusUnauthorized, w.Code)
}

// Catatan: untuk test token valid, Anda bisa generate JWT di test dan set Authorization header.
// Skipping here for brevity.
