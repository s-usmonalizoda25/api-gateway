package handlers

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/s-usmonalizoda25/api-gateway/models"
)

func bindMovie(t *testing.T, body string) (*models.CreateMovieRequest, error) {
	t.Helper()
	gin.SetMode(gin.TestMode)
	c, _ := gin.CreateTestContext(httptest.NewRecorder())
	c.Request = httptest.NewRequest(http.MethodPost, "/", strings.NewReader(body))
	c.Request.Header.Set("Content-Type", "application/json")

	var req models.CreateMovieRequest
	err := c.ShouldBindJSON(&req)
	return &req, err
}

func TestCreateMovieRequest_AgeLimit(t *testing.T) {
	const base = `"title":"Movie","description":"Long enough description","duration":120`

	// Регрессия: раньше фильм с age_limit = 0 создать было нельзя.
	req, err := bindMovie(t, `{`+base+`,"age_limit":0}`)
	if err != nil {
		t.Fatalf("age_limit 0 must be accepted: %v", err)
	}
	if *req.AgeLimit != 0 {
		t.Fatalf("got %d", *req.AgeLimit)
	}

	if _, err := bindMovie(t, `{`+base+`}`); err == nil {
		t.Fatal("missing age_limit must be rejected")
	}
	if _, err := bindMovie(t, `{`+base+`,"age_limit":30}`); err == nil {
		t.Fatal("age_limit 30 must be rejected")
	}
}

func TestGetAuthContext(t *testing.T) {
	gin.SetMode(gin.TestMode)

	tests := []struct {
		name      string
		userID    any
		role      any
		wantID    int64
		wantAdmin bool
		wantOK    bool
	}{
		{"user", float64(5), float64(1), 5, false, true},
		{"admin", float64(1), float64(2), 1, true, true},
		{"no user id", nil, float64(1), 0, false, false},
		{"wrong type does not panic", "5", float64(1), 0, false, false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			c, _ := gin.CreateTestContext(httptest.NewRecorder())
			if tt.userID != nil {
				c.Set("user_id", tt.userID)
			}
			c.Set("role", tt.role)

			id, admin, ok := getAuthContext(c)
			if id != tt.wantID || admin != tt.wantAdmin || ok != tt.wantOK {
				t.Fatalf("got (%d, %v, %v)", id, admin, ok)
			}
		})
	}
}
