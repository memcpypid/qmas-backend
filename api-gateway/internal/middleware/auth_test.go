package middleware

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
)

func TestJWTAuthRemovesSpoofedIdentityHeaders(t *testing.T) {
	gin.SetMode(gin.TestMode)
	t.Setenv("COOKIE_NAME_ACCESS", "access_token")
	t.Setenv("JWT_SECRET", "test-secret")

	router := gin.New()
	router.Use(JWTAuth(nil))
	router.GET("/health", func(c *gin.Context) {
		if got := c.GetHeader("X-User-ID"); got != "" {
			t.Fatalf("spoofed X-User-ID survived middleware: %q", got)
		}
		if got := c.GetHeader("X-User-IsAdmin"); got != "" {
			t.Fatalf("spoofed X-User-IsAdmin survived middleware: %q", got)
		}
		c.Status(http.StatusNoContent)
	})

	req := httptest.NewRequest(http.MethodGet, "/health", nil)
	req.Header.Set("X-User-ID", "victim")
	req.Header.Set("X-User-IsAdmin", "true")
	res := httptest.NewRecorder()
	router.ServeHTTP(res, req)

	if res.Code != http.StatusNoContent {
		t.Fatalf("unexpected status: %d", res.Code)
	}
}
