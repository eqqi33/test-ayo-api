package middleware_test

import (
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"test-ayo/internal/domain/entities"
	"test-ayo/internal/middleware"
	"test-ayo/internal/mocks"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
)

func init() {
	gin.SetMode(gin.TestMode)
}

// newProtectedRouter returns a router with AuthMiddleware wrapping a simple "ok" handler
func newProtectedRouter(authSvc *mocks.MockAuthService) *gin.Engine {
	r := gin.New()
	r.GET("/protected", middleware.AuthMiddleware(authSvc), func(c *gin.Context) {
		user, _ := c.Get("user")
		sessionID, _ := c.Get("session_id")
		c.JSON(http.StatusOK, gin.H{
			"user_id":    user.(*entities.User).ID,
			"session_id": sessionID.(uint),
		})
	})
	return r
}

func doAuthRequest(router *gin.Engine, token string) *httptest.ResponseRecorder {
	req := httptest.NewRequest(http.MethodGet, "/protected", nil)
	if token != "" {
		req.Header.Set("Authorization", token)
	}
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)
	return w
}

// ─── Missing header ───────────────────────────────────────────────────────────

func TestAuthMiddleware_NoHeader(t *testing.T) {
	svc := new(mocks.MockAuthService)
	router := newProtectedRouter(svc)

	w := doAuthRequest(router, "")

	assert.Equal(t, http.StatusUnauthorized, w.Code)
	assert.Contains(t, w.Body.String(), "authorization header required")
	svc.AssertNotCalled(t, "ValidateToken")
}

// ─── Wrong scheme ─────────────────────────────────────────────────────────────

func TestAuthMiddleware_WrongScheme(t *testing.T) {
	svc := new(mocks.MockAuthService)
	router := newProtectedRouter(svc)

	w := doAuthRequest(router, "Basic dXNlcjpwYXNz")

	assert.Equal(t, http.StatusUnauthorized, w.Code)
	assert.Contains(t, w.Body.String(), "Bearer scheme")
	svc.AssertNotCalled(t, "ValidateToken")
}

// ─── Empty token after Bearer ─────────────────────────────────────────────────

func TestAuthMiddleware_EmptyToken(t *testing.T) {
	svc := new(mocks.MockAuthService)
	router := newProtectedRouter(svc)

	w := doAuthRequest(router, "Bearer ")

	assert.Equal(t, http.StatusUnauthorized, w.Code)
	assert.Contains(t, w.Body.String(), "bearer token is empty")
	svc.AssertNotCalled(t, "ValidateToken")
}

// ─── Invalid / expired token ──────────────────────────────────────────────────

func TestAuthMiddleware_InvalidToken(t *testing.T) {
	svc := new(mocks.MockAuthService)
	svc.On("ValidateToken", mock.Anything, "invalid.token").
		Return(nil, uint(0), errors.New("invalid token"))
	router := newProtectedRouter(svc)

	w := doAuthRequest(router, "Bearer invalid.token")

	assert.Equal(t, http.StatusUnauthorized, w.Code)
	assert.Contains(t, w.Body.String(), "invalid or expired token")
	svc.AssertExpectations(t)
}

// ─── Valid token ──────────────────────────────────────────────────────────────

func TestAuthMiddleware_ValidToken(t *testing.T) {
	svc := new(mocks.MockAuthService)
	user := &entities.User{ID: 7, Name: "Alice", Email: "alice@example.com"}
	svc.On("ValidateToken", mock.Anything, "valid.jwt.token").
		Return(user, uint(42), nil)
	router := newProtectedRouter(svc)

	w := doAuthRequest(router, "Bearer valid.jwt.token")

	assert.Equal(t, http.StatusOK, w.Code)
	assert.Contains(t, w.Body.String(), `"user_id":7`)
	assert.Contains(t, w.Body.String(), `"session_id":42`)
	svc.AssertExpectations(t)
}

// ─── CORS middleware ──────────────────────────────────────────────────────────

func TestCORSMiddleware_Development_AllowsAll(t *testing.T) {
	r := gin.New()
	r.Use(middleware.CORS("development", []string{"http://localhost:3000"}))
	r.GET("/ping", func(c *gin.Context) { c.Status(http.StatusOK) })

	req := httptest.NewRequest(http.MethodGet, "/ping", nil)
	req.Header.Set("Origin", "http://any-origin.com")
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	assert.Equal(t, "*", w.Header().Get("Access-Control-Allow-Origin"))
	assert.Contains(t, w.Header().Get("Access-Control-Allow-Methods"), "GET")
	assert.Contains(t, w.Header().Get("Access-Control-Allow-Headers"), "Authorization")
}

func TestCORSMiddleware_Production_AllowsWhitelistedOrigin(t *testing.T) {
	allowedOrigins := []string{"https://test-ayo-frontend-production.up.railway.app", "http://localhost:3000"}
	r := gin.New()
	r.Use(middleware.CORS("production", allowedOrigins))
	r.GET("/ping", func(c *gin.Context) { c.Status(http.StatusOK) })

	req := httptest.NewRequest(http.MethodGet, "/ping", nil)
	req.Header.Set("Origin", "https://test-ayo-frontend-production.up.railway.app")
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	assert.Equal(t, "https://test-ayo-frontend-production.up.railway.app", w.Header().Get("Access-Control-Allow-Origin"))
	assert.Equal(t, "Origin", w.Header().Get("Vary"))
}

func TestCORSMiddleware_Production_BlocksUnknownOrigin(t *testing.T) {
	r := gin.New()
	r.Use(middleware.CORS("production", []string{"https://test-ayo-frontend-production.up.railway.app"}))
	r.GET("/ping", func(c *gin.Context) { c.Status(http.StatusOK) })

	req := httptest.NewRequest(http.MethodGet, "/ping", nil)
	req.Header.Set("Origin", "https://evil-site.com")
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	assert.Empty(t, w.Header().Get("Access-Control-Allow-Origin"))
}

func TestCORSMiddleware_Preflight(t *testing.T) {
	r := gin.New()
	r.Use(middleware.CORS("development", nil))
	r.OPTIONS("/ping", func(c *gin.Context) { c.Status(http.StatusOK) })

	req := httptest.NewRequest(http.MethodOptions, "/ping", nil)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusNoContent, w.Code)
}

// ─── SecurityHeaders middleware ───────────────────────────────────────────────

func TestSecurityHeaders_SetsAll(t *testing.T) {
	r := gin.New()
	r.Use(middleware.SecurityHeaders())
	r.GET("/ping", func(c *gin.Context) { c.Status(http.StatusOK) })

	req := httptest.NewRequest(http.MethodGet, "/ping", nil)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	assert.Equal(t, "nosniff", w.Header().Get("X-Content-Type-Options"))
	assert.Equal(t, "DENY", w.Header().Get("X-Frame-Options"))
	assert.Equal(t, "1; mode=block", w.Header().Get("X-XSS-Protection"))
	assert.Equal(t, "strict-origin-when-cross-origin", w.Header().Get("Referrer-Policy"))
}

// ─── RequestSizeLimiter middleware ────────────────────────────────────────────

func TestRequestSizeLimiter_AllowsSmallBody(t *testing.T) {
	r := gin.New()
	r.Use(middleware.RequestSizeLimiter(1024)) // 1 KB limit
	r.POST("/upload", func(c *gin.Context) { c.Status(http.StatusOK) })

	req := httptest.NewRequest(http.MethodPost, "/upload", nil)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)
}

// ─── RateLimiter middleware ───────────────────────────────────────────────────

func TestRateLimiter_AllowsWithinLimit(t *testing.T) {
	r := gin.New()
	r.Use(middleware.RateLimiter(10, 5)) // 10 req/s, burst 5
	r.GET("/ping", func(c *gin.Context) { c.Status(http.StatusOK) })

	req := httptest.NewRequest(http.MethodGet, "/ping", nil)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)
}

func TestRateLimiter_BlocksWhenExceeded(t *testing.T) {
	// burst=1 means only 1 token available; second request is immediately rejected
	r := gin.New()
	r.Use(middleware.RateLimiter(1, 1))
	r.GET("/ping", func(c *gin.Context) { c.Status(http.StatusOK) })

	doGet := func() int {
		req := httptest.NewRequest(http.MethodGet, "/ping", nil)
		// Use a fixed IP so both requests go through the same limiter
		req.RemoteAddr = "1.2.3.4:9999"
		w := httptest.NewRecorder()
		r.ServeHTTP(w, req)
		return w.Code
	}

	assert.Equal(t, http.StatusOK, doGet())              // first: token consumed
	assert.Equal(t, http.StatusTooManyRequests, doGet()) // second: no token left
}
