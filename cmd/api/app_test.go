package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"gojet/internal/auth"
	"gojet/internal/health"
	"gojet/internal/infra/apperror"
	"gojet/internal/infra/jwt"
	"gojet/internal/infra/middleware"
	"gojet/internal/infra/response"
	"gojet/internal/user"

	"github.com/gin-gonic/gin"
)

const testRouteJWTSecret = "test-secret"

func TestRegisterHTTPRoutesAuthBoundary(t *testing.T) {
	router := newProductionRouteEngine()

	tests := []struct {
		name          string
		method        string
		path          string
		authorization string
		wantStatus    int
		wantCode      int
		wantMessage   string
	}{
		{
			name:        "health without token",
			method:      http.MethodGet,
			path:        "/v1/health",
			wantCode:    http.StatusServiceUnavailable,
			wantMessage: "数据库连接未初始化",
		},
		{
			name:        "login without token",
			method:      http.MethodPost,
			path:        "/v1/auth/login",
			wantStatus:  http.StatusBadRequest,
			wantCode:    http.StatusBadRequest,
			wantMessage: apperror.InvalidParams,
		},
		{
			name:        "user list without token",
			method:      http.MethodGet,
			path:        "/v1/user",
			wantStatus:  http.StatusForbidden,
			wantCode:    http.StatusForbidden,
			wantMessage: apperror.TokenMissing,
		},
		{
			name:        "user path ending with login without token",
			method:      http.MethodGet,
			path:        "/v1/user/login",
			wantStatus:  http.StatusForbidden,
			wantCode:    http.StatusForbidden,
			wantMessage: apperror.TokenMissing,
		},
		{
			name:        "user path ending with health without token",
			method:      http.MethodGet,
			path:        "/v1/user/health",
			wantStatus:  http.StatusForbidden,
			wantCode:    http.StatusForbidden,
			wantMessage: apperror.TokenMissing,
		},
		{
			name:        "create user without token",
			method:      http.MethodPost,
			path:        "/v1/user",
			wantStatus:  http.StatusForbidden,
			wantCode:    http.StatusForbidden,
			wantMessage: apperror.TokenMissing,
		},
		{
			name:        "insert initial data without token",
			method:      http.MethodPost,
			path:        "/v1/user/insert",
			wantStatus:  http.StatusForbidden,
			wantCode:    http.StatusForbidden,
			wantMessage: apperror.TokenMissing,
		},
		{
			name:        "update user without token",
			method:      http.MethodPut,
			path:        "/v1/user/1",
			wantStatus:  http.StatusForbidden,
			wantCode:    http.StatusForbidden,
			wantMessage: apperror.TokenMissing,
		},
		{
			name:        "delete user without token",
			method:      http.MethodDelete,
			path:        "/v1/user/1",
			wantStatus:  http.StatusForbidden,
			wantCode:    http.StatusForbidden,
			wantMessage: apperror.TokenMissing,
		},
		{
			name:          "user list with invalid token",
			method:        http.MethodGet,
			path:          "/v1/user",
			authorization: "Bearer not-a-jwt",
			wantStatus:    http.StatusForbidden,
			wantCode:      http.StatusForbidden,
			wantMessage:   apperror.TokenInvalid,
		},
		{
			name:       "unknown path ending with health",
			method:     http.MethodGet,
			path:       "/v1/anything/health",
			wantStatus: http.StatusNotFound,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req := httptest.NewRequest(tt.method, tt.path, nil)
			if tt.authorization != "" {
				req.Header.Set("Authorization", tt.authorization)
			}
			rec := httptest.NewRecorder()
			router.ServeHTTP(rec, req)

			if tt.wantStatus != 0 && rec.Code != tt.wantStatus {
				t.Fatalf("status = %d, want %d, body = %s", rec.Code, tt.wantStatus, rec.Body.String())
			}
			if tt.wantMessage == "" {
				return
			}

			var body response.Response
			if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
				t.Fatalf("decode response: %v, body = %s", err, rec.Body.String())
			}
			if tt.wantCode != 0 && body.Code != tt.wantCode {
				t.Fatalf("code = %d, want %d", body.Code, tt.wantCode)
			}
			if body.Message != tt.wantMessage {
				t.Fatalf("message = %q, want %q", body.Message, tt.wantMessage)
			}
		})
	}
}

func TestProtectedRouteAllowsValidToken(t *testing.T) {
	router := newAuthorizedUserRouteEngine()
	accessToken, err := jwt.SignAccess(jwt.Context{ID: 1, Username: "包子"}, testRouteJWTSecret, time.Hour)
	if err != nil {
		t.Fatalf("SignAccess() error = %v", err)
	}

	req := httptest.NewRequest(http.MethodGet, "/v1/user", nil)
	req.Header.Set("Authorization", "Bearer "+accessToken)
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d, body = %s", rec.Code, http.StatusOK, rec.Body.String())
	}
	if rec.Body.String() != "handler" {
		t.Fatalf("body = %q, want handler", rec.Body.String())
	}
}

func newProductionRouteEngine() *gin.Engine {
	gin.SetMode(gin.TestMode)
	engine := gin.New()
	registerHTTPRoutes(
		engine,
		testRouteJWTSecret,
		health.New(nil, "test"),
		auth.NewHandler(nil),
		user.NewHandler(nil),
	)
	return engine
}

func newAuthorizedUserRouteEngine() *gin.Engine {
	gin.SetMode(gin.TestMode)
	engine := gin.New()
	health.New(nil, "test").RegisterRoutes(engine)
	auth.NewHandler(nil).RegisterRoutes(engine)

	protected := engine.Group("")
	protected.Use(middleware.JWT(testRouteJWTSecret))
	protected.GET("/v1/user", func(c *gin.Context) {
		c.String(http.StatusOK, "handler")
	})
	return engine
}
