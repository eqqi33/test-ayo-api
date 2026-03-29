package handlers_test

import (
	"errors"
	"net/http"
	"testing"

	"test-ayo/internal/domain/entities"
	"test-ayo/internal/handlers"
	"test-ayo/internal/mocks"
	"test-ayo/internal/models"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
)

func newTeamRouter(h *handlers.TeamHandler) *gin.Engine {
	r := gin.New()
	r.POST("/teams", h.Create)
	r.GET("/teams", h.GetAll)
	r.GET("/teams/:id", h.GetByID)
	r.PUT("/teams/:id", h.Update)
	r.DELETE("/teams/:id", h.Delete)
	return r
}

func sampleTeam() *entities.Team {
	return &entities.Team{ID: 1, Name: "Persija", YearFounded: 1928, Address: "Jl. A", City: "Jakarta"}
}

// ─── Create ───────────────────────────────────────────────────────────────────

func TestTeamHandler_Create_Success(t *testing.T) {
	svc := new(mocks.MockTeamService)
	h := handlers.NewTeamHandler(svc)
	router := newTeamRouter(h)

	svc.On("Create", mock.Anything, mock.AnythingOfType("*models.CreateTeamRequest")).Return(sampleTeam(), nil)

	body := map[string]interface{}{
		"name":         "Persija",
		"year_founded": 1928,
		"address":      "Jl. A",
		"city":         "Jakarta",
	}
	w := doRequest(router, "POST", "/teams", body)

	assert.Equal(t, http.StatusCreated, w.Code)
	resp := parseResponse(t, w)
	assert.Equal(t, "success", resp.Status)
	svc.AssertExpectations(t)
}

func TestTeamHandler_Create_InvalidBody(t *testing.T) {
	svc := new(mocks.MockTeamService)
	h := handlers.NewTeamHandler(svc)
	router := newTeamRouter(h)

	// Missing name, address, city, year_founded
	w := doRequest(router, "POST", "/teams", map[string]interface{}{"name": "X"})

	assert.Equal(t, http.StatusBadRequest, w.Code)
}

func TestTeamHandler_Create_NameConflict(t *testing.T) {
	svc := new(mocks.MockTeamService)
	h := handlers.NewTeamHandler(svc)
	router := newTeamRouter(h)

	svc.On("Create", mock.Anything, mock.Anything).Return(nil, errors.New("team name already exists"))

	body := map[string]interface{}{"name": "Persija", "year_founded": 1928, "address": "Jl. A", "city": "Jakarta"}
	w := doRequest(router, "POST", "/teams", body)

	assert.Equal(t, http.StatusConflict, w.Code)
}

func TestTeamHandler_Create_ServiceError(t *testing.T) {
	svc := new(mocks.MockTeamService)
	h := handlers.NewTeamHandler(svc)
	router := newTeamRouter(h)

	svc.On("Create", mock.Anything, mock.Anything).Return(nil, errors.New("db error"))

	body := map[string]interface{}{"name": "Persija", "year_founded": 1928, "address": "Jl. A", "city": "Jakarta"}
	w := doRequest(router, "POST", "/teams", body)

	assert.Equal(t, http.StatusInternalServerError, w.Code)
}

// ─── GetAll ───────────────────────────────────────────────────────────────────

func TestTeamHandler_GetAll_Success(t *testing.T) {
	svc := new(mocks.MockTeamService)
	h := handlers.NewTeamHandler(svc)
	router := newTeamRouter(h)

	teams := []*entities.Team{sampleTeam(), {ID: 2, Name: "Arema"}}
	svc.On("GetAll", mock.Anything, mock.Anything, mock.Anything, mock.Anything).Return(teams, int64(2), nil)

	w := doRequest(router, "GET", "/teams", nil)

	assert.Equal(t, http.StatusOK, w.Code)
	resp := parseResponse(t, w)
	assert.Equal(t, "success", resp.Status)
}

func TestTeamHandler_GetAll_ServiceError(t *testing.T) {
	svc := new(mocks.MockTeamService)
	h := handlers.NewTeamHandler(svc)
	router := newTeamRouter(h)

	svc.On("GetAll", mock.Anything, mock.Anything, mock.Anything, mock.Anything).Return(nil, int64(0), errors.New("db error"))

	w := doRequest(router, "GET", "/teams", nil)

	assert.Equal(t, http.StatusInternalServerError, w.Code)
}

// ─── GetByID ──────────────────────────────────────────────────────────────────

func TestTeamHandler_GetByID_Success(t *testing.T) {
	svc := new(mocks.MockTeamService)
	h := handlers.NewTeamHandler(svc)
	router := newTeamRouter(h)

	svc.On("GetByID", mock.Anything, uint(1)).Return(sampleTeam(), nil)

	w := doRequest(router, "GET", "/teams/1", nil)

	assert.Equal(t, http.StatusOK, w.Code)
}

func TestTeamHandler_GetByID_NotFound(t *testing.T) {
	svc := new(mocks.MockTeamService)
	h := handlers.NewTeamHandler(svc)
	router := newTeamRouter(h)

	svc.On("GetByID", mock.Anything, uint(99)).Return(nil, errors.New("team not found"))

	w := doRequest(router, "GET", "/teams/99", nil)

	assert.Equal(t, http.StatusNotFound, w.Code)
}

func TestTeamHandler_GetByID_InvalidID(t *testing.T) {
	svc := new(mocks.MockTeamService)
	h := handlers.NewTeamHandler(svc)
	router := newTeamRouter(h)

	w := doRequest(router, "GET", "/teams/abc", nil)

	assert.Equal(t, http.StatusBadRequest, w.Code)
}

// ─── Update ───────────────────────────────────────────────────────────────────

func TestTeamHandler_Update_Success(t *testing.T) {
	svc := new(mocks.MockTeamService)
	h := handlers.NewTeamHandler(svc)
	router := newTeamRouter(h)

	updated := sampleTeam()
	updated.City = "Surabaya"
	svc.On("Update", mock.Anything, uint(1), mock.AnythingOfType("*models.UpdateTeamRequest")).Return(updated, nil)

	body := map[string]string{"city": "Surabaya"}
	w := doRequest(router, "PUT", "/teams/1", body)

	assert.Equal(t, http.StatusOK, w.Code)
	svc.AssertExpectations(t)
}

func TestTeamHandler_Update_NotFound(t *testing.T) {
	svc := new(mocks.MockTeamService)
	h := handlers.NewTeamHandler(svc)
	router := newTeamRouter(h)

	svc.On("Update", mock.Anything, uint(99), mock.Anything).Return(nil, errors.New("team not found"))

	w := doRequest(router, "PUT", "/teams/99", map[string]string{"city": "Jakarta"})

	assert.Equal(t, http.StatusNotFound, w.Code)
}

func TestTeamHandler_Update_NameConflict(t *testing.T) {
	svc := new(mocks.MockTeamService)
	h := handlers.NewTeamHandler(svc)
	router := newTeamRouter(h)

	svc.On("Update", mock.Anything, uint(1), mock.Anything).Return(nil, errors.New("team name already exists"))

	w := doRequest(router, "PUT", "/teams/1", map[string]string{"name": "Arema"})

	assert.Equal(t, http.StatusConflict, w.Code)
}

// ─── Delete ───────────────────────────────────────────────────────────────────

func TestTeamHandler_Delete_Success(t *testing.T) {
	svc := new(mocks.MockTeamService)
	h := handlers.NewTeamHandler(svc)
	router := newTeamRouter(h)

	svc.On("Delete", mock.Anything, uint(1)).Return(nil)

	w := doRequest(router, "DELETE", "/teams/1", nil)

	assert.Equal(t, http.StatusOK, w.Code)
}

func TestTeamHandler_Delete_NotFound(t *testing.T) {
	svc := new(mocks.MockTeamService)
	h := handlers.NewTeamHandler(svc)
	router := newTeamRouter(h)

	svc.On("Delete", mock.Anything, uint(99)).Return(errors.New("team not found"))

	w := doRequest(router, "DELETE", "/teams/99", nil)

	assert.Equal(t, http.StatusNotFound, w.Code)
}

// ─── Static helpers reused across test files ─────────────────────────────────

// Ensure models.UpdateTeamRequest is imported (avoids unused-import compiler error)
var _ = models.UpdateTeamRequest{}
