package handlers_test

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"test-ayo/internal/domain/entities"
	"test-ayo/internal/handlers"
	"test-ayo/internal/mocks"
	"test-ayo/internal/models"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
)

func init() {
	gin.SetMode(gin.TestMode)
}

func newAuthRouter(h *handlers.AuthHandler) *gin.Engine {
	r := gin.New()
	r.POST("/auth/register", h.Register)
	r.POST("/auth/login", h.Login)
	r.POST("/auth/logout", func(c *gin.Context) {
		c.Set("session_id", uint(1))
		h.Logout(c)
	})
	return r
}

func doRequest(router *gin.Engine, method, path string, body interface{}) *httptest.ResponseRecorder {
	var buf bytes.Buffer
	if body != nil {
		json.NewEncoder(&buf).Encode(body)
	}
	req := httptest.NewRequest(method, path, &buf)
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)
	return w
}

func parseResponse(t *testing.T, w *httptest.ResponseRecorder) models.Response {
	t.Helper()
	var resp models.Response
	err := json.Unmarshal(w.Body.Bytes(), &resp)
	assert.NoError(t, err)
	return resp
}

// ─── Register ─────────────────────────────────────────────────────────────────

func TestAuthHandler_Register_Success(t *testing.T) {
	svc := new(mocks.MockAuthService)
	h := handlers.NewAuthHandler(svc)
	router := newAuthRouter(h)

	user := &entities.User{ID: 1, Name: "Alice", Email: "alice@example.com"}
	svc.On("Register", mock.Anything, "Alice", "alice@example.com", "password123").Return(user, nil)

	body := map[string]string{"name": "Alice", "email": "alice@example.com", "password": "password123"}
	w := doRequest(router, "POST", "/auth/register", body)

	assert.Equal(t, http.StatusCreated, w.Code)
	resp := parseResponse(t, w)
	assert.Equal(t, "success", resp.Status)
	svc.AssertExpectations(t)
}

func TestAuthHandler_Register_InvalidBody(t *testing.T) {
	svc := new(mocks.MockAuthService)
	h := handlers.NewAuthHandler(svc)
	router := newAuthRouter(h)

	// Missing required fields
	w := doRequest(router, "POST", "/auth/register", map[string]string{"name": "A"})

	assert.Equal(t, http.StatusBadRequest, w.Code)
}

func TestAuthHandler_Register_EmailConflict(t *testing.T) {
	svc := new(mocks.MockAuthService)
	h := handlers.NewAuthHandler(svc)
	router := newAuthRouter(h)

	svc.On("Register", mock.Anything, "Alice", "alice@example.com", "password123").
		Return(nil, errors.New("email already registered"))

	body := map[string]string{"name": "Alice", "email": "alice@example.com", "password": "password123"}
	w := doRequest(router, "POST", "/auth/register", body)

	assert.Equal(t, http.StatusConflict, w.Code)
	resp := parseResponse(t, w)
	assert.Equal(t, "error", resp.Status)
}

func TestAuthHandler_Register_ServiceError(t *testing.T) {
	svc := new(mocks.MockAuthService)
	h := handlers.NewAuthHandler(svc)
	router := newAuthRouter(h)

	svc.On("Register", mock.Anything, mock.Anything, mock.Anything, mock.Anything).
		Return(nil, errors.New("internal db error"))

	body := map[string]string{"name": "Alice", "email": "alice@test.com", "password": "password123"}
	w := doRequest(router, "POST", "/auth/register", body)

	assert.Equal(t, http.StatusInternalServerError, w.Code)
}

// ─── Login ────────────────────────────────────────────────────────────────────

func TestAuthHandler_Login_Success(t *testing.T) {
	svc := new(mocks.MockAuthService)
	h := handlers.NewAuthHandler(svc)
	router := newAuthRouter(h)

	user := &entities.User{ID: 1, Name: "Alice", Email: "alice@example.com"}
	svc.On("Login", mock.Anything, "alice@example.com", "password123").Return("jwt.token.here", user, nil)

	body := map[string]string{"email": "alice@example.com", "password": "password123"}
	w := doRequest(router, "POST", "/auth/login", body)

	assert.Equal(t, http.StatusOK, w.Code)
	resp := parseResponse(t, w)
	assert.Equal(t, "success", resp.Status)
	svc.AssertExpectations(t)
}

func TestAuthHandler_Login_InvalidCredentials(t *testing.T) {
	svc := new(mocks.MockAuthService)
	h := handlers.NewAuthHandler(svc)
	router := newAuthRouter(h)

	svc.On("Login", mock.Anything, "alice@example.com", "wrong").Return("", nil, errors.New("invalid credentials"))

	body := map[string]string{"email": "alice@example.com", "password": "wrong"}
	w := doRequest(router, "POST", "/auth/login", body)

	assert.Equal(t, http.StatusUnauthorized, w.Code)
}

func TestAuthHandler_Login_InvalidBody(t *testing.T) {
	svc := new(mocks.MockAuthService)
	h := handlers.NewAuthHandler(svc)
	router := newAuthRouter(h)

	w := doRequest(router, "POST", "/auth/login", map[string]string{"email": "not-an-email"})

	assert.Equal(t, http.StatusBadRequest, w.Code)
}

// ─── Logout ───────────────────────────────────────────────────────────────────

func TestAuthHandler_Logout_Success(t *testing.T) {
	svc := new(mocks.MockAuthService)
	h := handlers.NewAuthHandler(svc)
	router := newAuthRouter(h)

	svc.On("Logout", mock.MatchedBy(func(ctx context.Context) bool { return true }), uint(1)).Return(nil)

	w := doRequest(router, "POST", "/auth/logout", nil)

	assert.Equal(t, http.StatusOK, w.Code)
	svc.AssertExpectations(t)
}

func TestAuthHandler_Logout_ServiceFails(t *testing.T) {
	svc := new(mocks.MockAuthService)
	h := handlers.NewAuthHandler(svc)
	router := newAuthRouter(h)

	svc.On("Logout", mock.Anything, uint(1)).Return(errors.New("session error"))

	w := doRequest(router, "POST", "/auth/logout", nil)

	assert.Equal(t, http.StatusInternalServerError, w.Code)
}
