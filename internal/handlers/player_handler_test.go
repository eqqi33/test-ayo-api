package handlers_test

import (
	"errors"
	"net/http"
	"testing"

	"test-ayo/internal/domain/entities"
	"test-ayo/internal/handlers"
	"test-ayo/internal/mocks"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
)

func newPlayerRouter(h *handlers.PlayerHandler) *gin.Engine {
	r := gin.New()
	r.POST("/teams/:id/players", h.Create)
	r.GET("/teams/:id/players", h.GetByTeam)
	r.GET("/players/:id", h.GetByID)
	r.PUT("/players/:id", h.Update)
	r.DELETE("/players/:id", h.Delete)
	return r
}

func samplePlayer() *entities.Player {
	return &entities.Player{
		ID:           1,
		TeamID:       1,
		Name:         "Budi",
		Height:       175,
		Weight:       70,
		Position:     entities.PositionStriker,
		JerseyNumber: 9,
	}
}

// ─── Create ───────────────────────────────────────────────────────────────────

func TestPlayerHandler_Create_Success(t *testing.T) {
	svc := new(mocks.MockPlayerService)
	h := handlers.NewPlayerHandler(svc)
	router := newPlayerRouter(h)

	svc.On("Create", mock.Anything, uint(1), mock.AnythingOfType("*models.CreatePlayerRequest")).
		Return(samplePlayer(), nil)

	body := map[string]interface{}{
		"name":          "Budi",
		"height":        175.0,
		"weight":        70.0,
		"position":      "penyerang",
		"jersey_number": 9,
	}
	w := doRequest(router, "POST", "/teams/1/players", body)

	assert.Equal(t, http.StatusCreated, w.Code)
	resp := parseResponse(t, w)
	assert.Equal(t, "success", resp.Status)
	svc.AssertExpectations(t)
}

func TestPlayerHandler_Create_InvalidBody(t *testing.T) {
	svc := new(mocks.MockPlayerService)
	h := handlers.NewPlayerHandler(svc)
	router := newPlayerRouter(h)

	// Missing required fields
	w := doRequest(router, "POST", "/teams/1/players", map[string]interface{}{"name": "Budi"})

	assert.Equal(t, http.StatusBadRequest, w.Code)
}

func TestPlayerHandler_Create_TeamNotFound(t *testing.T) {
	svc := new(mocks.MockPlayerService)
	h := handlers.NewPlayerHandler(svc)
	router := newPlayerRouter(h)

	svc.On("Create", mock.Anything, uint(99), mock.Anything).Return(nil, errors.New("team not found"))

	body := map[string]interface{}{"name": "Budi", "height": 175.0, "weight": 70.0, "position": "penyerang", "jersey_number": 9}
	w := doRequest(router, "POST", "/teams/99/players", body)

	assert.Equal(t, http.StatusNotFound, w.Code)
}

func TestPlayerHandler_Create_JerseyConflict(t *testing.T) {
	svc := new(mocks.MockPlayerService)
	h := handlers.NewPlayerHandler(svc)
	router := newPlayerRouter(h)

	svc.On("Create", mock.Anything, uint(1), mock.Anything).Return(nil, errors.New("jersey number 9 is already taken in this team"))

	body := map[string]interface{}{"name": "Budi", "height": 175.0, "weight": 70.0, "position": "penyerang", "jersey_number": 9}
	w := doRequest(router, "POST", "/teams/1/players", body)

	assert.Equal(t, http.StatusConflict, w.Code)
}

func TestPlayerHandler_Create_InvalidPosition(t *testing.T) {
	svc := new(mocks.MockPlayerService)
	h := handlers.NewPlayerHandler(svc)
	router := newPlayerRouter(h)

	svc.On("Create", mock.Anything, uint(1), mock.Anything).Return(nil, errors.New("invalid position: must be one of penyerang, gelandang, bertahan, penjaga gawang"))

	body := map[string]interface{}{"name": "Budi", "height": 175.0, "weight": 70.0, "position": "invalid", "jersey_number": 9}
	w := doRequest(router, "POST", "/teams/1/players", body)

	assert.Equal(t, http.StatusBadRequest, w.Code)
}

// ─── GetByTeam ────────────────────────────────────────────────────────────────

func TestPlayerHandler_GetByTeam_Success(t *testing.T) {
	svc := new(mocks.MockPlayerService)
	h := handlers.NewPlayerHandler(svc)
	router := newPlayerRouter(h)

	players := []*entities.Player{samplePlayer()}
	svc.On("GetByTeam", mock.Anything, uint(1), mock.Anything, mock.Anything, mock.Anything, mock.Anything).Return(players, int64(1), nil)

	w := doRequest(router, "GET", "/teams/1/players", nil)

	assert.Equal(t, http.StatusOK, w.Code)
}

func TestPlayerHandler_GetByTeam_TeamNotFound(t *testing.T) {
	svc := new(mocks.MockPlayerService)
	h := handlers.NewPlayerHandler(svc)
	router := newPlayerRouter(h)

	svc.On("GetByTeam", mock.Anything, uint(99), mock.Anything, mock.Anything, mock.Anything, mock.Anything).Return(nil, int64(0), errors.New("team not found"))

	w := doRequest(router, "GET", "/teams/99/players", nil)

	assert.Equal(t, http.StatusNotFound, w.Code)
}

// ─── GetByID ──────────────────────────────────────────────────────────────────

func TestPlayerHandler_GetByID_Success(t *testing.T) {
	svc := new(mocks.MockPlayerService)
	h := handlers.NewPlayerHandler(svc)
	router := newPlayerRouter(h)

	svc.On("GetByID", mock.Anything, uint(1)).Return(samplePlayer(), nil)

	w := doRequest(router, "GET", "/players/1", nil)

	assert.Equal(t, http.StatusOK, w.Code)
}

func TestPlayerHandler_GetByID_NotFound(t *testing.T) {
	svc := new(mocks.MockPlayerService)
	h := handlers.NewPlayerHandler(svc)
	router := newPlayerRouter(h)

	svc.On("GetByID", mock.Anything, uint(99)).Return(nil, errors.New("player not found"))

	w := doRequest(router, "GET", "/players/99", nil)

	assert.Equal(t, http.StatusNotFound, w.Code)
}

// ─── Update ───────────────────────────────────────────────────────────────────

func TestPlayerHandler_Update_Success(t *testing.T) {
	svc := new(mocks.MockPlayerService)
	h := handlers.NewPlayerHandler(svc)
	router := newPlayerRouter(h)

	updated := samplePlayer()
	updated.Name = "Updated Name"
	svc.On("Update", mock.Anything, uint(1), mock.AnythingOfType("*models.UpdatePlayerRequest")).Return(updated, nil)

	body := map[string]string{"name": "Updated Name"}
	w := doRequest(router, "PUT", "/players/1", body)

	assert.Equal(t, http.StatusOK, w.Code)
}

func TestPlayerHandler_Update_NotFound(t *testing.T) {
	svc := new(mocks.MockPlayerService)
	h := handlers.NewPlayerHandler(svc)
	router := newPlayerRouter(h)

	svc.On("Update", mock.Anything, uint(99), mock.Anything).Return(nil, errors.New("player not found"))

	w := doRequest(router, "PUT", "/players/99", map[string]string{"name": "XY"})

	assert.Equal(t, http.StatusNotFound, w.Code)
}

// ─── Delete ───────────────────────────────────────────────────────────────────

func TestPlayerHandler_Delete_Success(t *testing.T) {
	svc := new(mocks.MockPlayerService)
	h := handlers.NewPlayerHandler(svc)
	router := newPlayerRouter(h)

	svc.On("Delete", mock.Anything, uint(1)).Return(nil)

	w := doRequest(router, "DELETE", "/players/1", nil)

	assert.Equal(t, http.StatusOK, w.Code)
}

func TestPlayerHandler_Delete_NotFound(t *testing.T) {
	svc := new(mocks.MockPlayerService)
	h := handlers.NewPlayerHandler(svc)
	router := newPlayerRouter(h)

	svc.On("Delete", mock.Anything, uint(99)).Return(errors.New("player not found"))

	w := doRequest(router, "DELETE", "/players/99", nil)

	assert.Equal(t, http.StatusNotFound, w.Code)
}
