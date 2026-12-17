package middleware

import (
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	gojwt "github.com/golang-jwt/jwt/v5"
	"github.com/s-usmonalizoda25/api-gateway/models/permission"
	"github.com/s-usmonalizoda25/api-gateway/pkg/jwt"
	"go.uber.org/zap"
)

func newRouter(parser *jwt.Parser, perm string) *gin.Engine {
	gin.SetMode(gin.TestMode)
	r := gin.New()
	r.GET("/x", AuthMiddleware(parser, zap.NewNop()), CheckPermission(zap.NewNop(), perm), func(c *gin.Context) {
		c.Status(http.StatusOK)
	})
	return r
}

func token(t *testing.T, p *jwt.Parser, typ string, role float64, exp time.Duration) string {
	t.Helper()
	s, err := p.NewToken(gojwt.MapClaims{
		"user_id": float64(1),
		"role":    role,
		"type":    typ,
		"exp":     time.Now().Add(exp).Unix(),
	})
	if err != nil {
		t.Fatal(err)
	}
	return s
}

func do(r *gin.Engine, header string) int {
	req := httptest.NewRequest(http.MethodGet, "/x", nil)
	if header != "" {
		req.Header.Set("Authorization", header)
	}
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)
	return w.Code
}

func TestAuthAndPermissions(t *testing.T) {
	p := jwt.NewParser("test-secret")
	other := jwt.NewParser("another-secret")

	tests := []struct {
		name   string
		perm   string
		header string
		want   int
	}{
		{"no header", permission.MovieList, "", http.StatusUnauthorized},
		{"not bearer", permission.MovieList, "Token abc", http.StatusUnauthorized},
		{"garbage token", permission.MovieList, "Bearer abc", http.StatusUnauthorized},
		{"expired", permission.MovieList, "Bearer " + token(t, p, "access", 1, -time.Minute), http.StatusUnauthorized},
		{"wrong key", permission.MovieList, "Bearer " + token(t, other, "access", 1, time.Minute), http.StatusUnauthorized},
		{"refresh instead of access", permission.MovieList, "Bearer " + token(t, p, "refresh", 1, time.Minute), http.StatusUnauthorized},
		{"user allowed", permission.BookingCreate, "Bearer " + token(t, p, "access", 1, time.Minute), http.StatusOK},
		{"user forbidden admin action", permission.MovieCreate, "Bearer " + token(t, p, "access", 1, time.Minute), http.StatusForbidden},
		{"admin allowed", permission.MovieCreate, "Bearer " + token(t, p, "access", 2, time.Minute), http.StatusOK},
		{"role 0 forbidden", permission.MovieList, "Bearer " + token(t, p, "access", 0, time.Minute), http.StatusForbidden},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := do(newRouter(p, tt.perm), tt.header); got != tt.want {
				t.Fatalf("got %d, want %d", got, tt.want)
			}
		})
	}
}
