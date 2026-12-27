package middleware

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"gojet/internal/infra/apperror"
	"gojet/internal/infra/jwt"
	"gojet/internal/infra/response"

	"github.com/gin-gonic/gin"
)

const testJWTSecret = "test-secret"

func TestJWTRequiresTokenOnProtectedPath(t *testing.T) {
	router := newJWTTestRouter(t)

	tests := []string{"/v1/user", "/v1/user/login"}
	for _, path := range tests {
		t.Run(path, func(t *testing.T) {
			rec := performRequest(router, http.MethodGet, path, "")
			if rec.Code != http.StatusForbidden {
				t.Fatalf("status = %d, want %d", rec.Code, http.StatusForbidden)
			}

			body := decodeResponse(t, rec)
			if body.Message != apperror.TokenMissing {
				t.Fatalf("message = %q, want %q", body.Message, apperror.TokenMissing)
			}
		})
	}
}

func TestJWTRejectsInvalidAuthorization(t *testing.T) {
	router := newJWTTestRouter(t)
	refreshToken, err := jwt.SignRefresh(jwt.Context{ID: 1, Username: "包子"}, testJWTSecret, time.Hour)
	if err != nil {
		t.Fatalf("SignRefresh() error = %v", err)
	}
	expiredToken, err := jwt.SignAccess(jwt.Context{ID: 1, Username: "包子"}, testJWTSecret, -time.Hour)
	if err != nil {
		t.Fatalf("SignAccess() expired error = %v", err)
	}

	tests := []struct {
		name   string
		header string
	}{
		{name: "missing bearer prefix", header: "token-without-bearer"},
		{name: "empty bearer token", header: "Bearer "},
		{name: "invalid token", header: "Bearer not-a-jwt"},
		{name: "refresh token", header: "Bearer " + refreshToken},
		{name: "expired token", header: "Bearer " + expiredToken},
		{name: "token signed with other secret", header: "Bearer " + mustAccessToken(t, "other-secret")},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			rec := performRequest(router, http.MethodGet, "/v1/user", tt.header)
			if rec.Code != http.StatusForbidden {
				t.Fatalf("status = %d, want %d", rec.Code, http.StatusForbidden)
			}

			body := decodeResponse(t, rec)
			if body.Message != apperror.TokenInvalid {
				t.Fatalf("message = %q, want %q", body.Message, apperror.TokenInvalid)
			}
		})
	}
}

func TestJWTAllowsValidAccessToken(t *testing.T) {
	router := newJWTTestRouter(t)
	accessToken := mustAccessToken(t, testJWTSecret)

	rec := performRequest(router, http.MethodGet, "/v1/user", "Bearer "+accessToken)
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d, body = %s", rec.Code, http.StatusOK, rec.Body.String())
	}

	var payload map[string]any
	if err := json.Unmarshal(rec.Body.Bytes(), &payload); err != nil {
		t.Fatalf("decode handler payload: %v", err)
	}
	if payload["userid"] != float64(7) {
		t.Fatalf("userid = %v, want 7", payload["userid"])
	}
	if payload["username"] != "包子" {
		t.Fatalf("username = %v, want 包子", payload["username"])
	}
	if payload["token"] != accessToken {
		t.Fatalf("token = %v, want access token", payload["token"])
	}
}

func newJWTTestRouter(t *testing.T) *gin.Engine {
	t.Helper()
	gin.SetMode(gin.TestMode)
	router := gin.New()
	router.Use(JWT(testJWTSecret))
	router.GET("/v1/user", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{
			"userid":   c.GetInt("userid"),
			"username": c.GetString("username"),
			"token":    c.GetString("token"),
		})
	})
	router.GET("/v1/user/login", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"ok": true})
	})
	return router
}

func mustAccessToken(t *testing.T, secret string) string {
	t.Helper()
	accessToken, err := jwt.SignAccess(jwt.Context{ID: 7, Username: "包子"}, secret, time.Hour)
	if err != nil {
		t.Fatalf("SignAccess() error = %v", err)
	}
	return accessToken
}

func performRequest(router http.Handler, method, path, authorization string) *httptest.ResponseRecorder {
	req := httptest.NewRequest(method, path, nil)
	if authorization != "" {
		req.Header.Set("Authorization", authorization)
	}
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)
	return rec
}

func decodeResponse(t *testing.T, rec *httptest.ResponseRecorder) response.Response {
	t.Helper()
	var body response.Response
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatalf("decode response: %v, body = %s", err, rec.Body.String())
	}
	return body
}
