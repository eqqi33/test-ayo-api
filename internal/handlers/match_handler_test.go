package handlers_test

import (
	"errors"
	"net/http"
	"testing"
	"time"

	"test-ayo/internal/domain/entities"
	"test-ayo/internal/handlers"
	"test-ayo/internal/mocks"
	"test-ayo/internal/models"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
)

func newMatchRouter(h *handlers.MatchHandler) *gin.Engine {
	r := gin.New()
	r.POST("/matches", h.Create)
	r.GET("/matches", h.GetAll)
	r.GET("/matches/:id", h.GetByID)
	r.PUT("/matches/:id", h.Update)
	r.DELETE("/matches/:id", h.Delete)
	r.POST("/matches/:id/result", h.ReportResult)
	r.GET("/matches/:id/result", h.GetResult)
	return r
}

func sampleMatchEntity() *entities.Match {
	return &entities.Match{
		ID:         1,
		MatchDate:  time.Date(2025, 5, 10, 19, 0, 0, 0, time.UTC),
		HomeTeamID: 1,
		AwayTeamID: 2,
		Status:     entities.MatchStatusScheduled,
		HomeTeam:   entities.Team{ID: 1, Name: "Home FC"},
		AwayTeam:   entities.Team{ID: 2, Name: "Away FC"},
	}
}

func sampleMatchResultResponse() *models.MatchResultResponse {
	return &models.MatchResultResponse{
		MatchID:     1,
		HomeScore:   2,
		AwayScore:   1,
		FinalStatus: entities.ResultHomeWin,
		Goals:       []models.GoalResponse{},
	}
}

// ─── Create ───────────────────────────────────────────────────────────────────

func TestMatchHandler_Create_Success(t *testing.T) {
	svc := new(mocks.MockMatchService)
	h := handlers.NewMatchHandler(svc)
	router := newMatchRouter(h)

	svc.On("Create", mock.Anything, mock.AnythingOfType("*models.CreateMatchRequest")).Return(sampleMatchEntity(), nil)

	body := map[string]interface{}{
		"match_date":   "2025-05-10",
		"match_time":   "19:00",
		"home_team_id": 1,
		"away_team_id": 2,
	}
	w := doRequest(router, "POST", "/matches", body)

	assert.Equal(t, http.StatusCreated, w.Code)
	resp := parseResponse(t, w)
	assert.Equal(t, "success", resp.Status)
	svc.AssertExpectations(t)
}

func TestMatchHandler_Create_InvalidBody(t *testing.T) {
	svc := new(mocks.MockMatchService)
	h := handlers.NewMatchHandler(svc)
	router := newMatchRouter(h)

	// Missing required fields
	w := doRequest(router, "POST", "/matches", map[string]interface{}{"match_date": "2025-05-10"})

	assert.Equal(t, http.StatusBadRequest, w.Code)
}

func TestMatchHandler_Create_SameTeam(t *testing.T) {
	svc := new(mocks.MockMatchService)
	h := handlers.NewMatchHandler(svc)
	router := newMatchRouter(h)

	svc.On("Create", mock.Anything, mock.Anything).Return(nil, errors.New("home team and away team must be different"))

	body := map[string]interface{}{"match_date": "2025-05-10", "match_time": "19:00", "home_team_id": 1, "away_team_id": 1}
	w := doRequest(router, "POST", "/matches", body)

	assert.Equal(t, http.StatusBadRequest, w.Code)
}

func TestMatchHandler_Create_TeamNotFound(t *testing.T) {
	svc := new(mocks.MockMatchService)
	h := handlers.NewMatchHandler(svc)
	router := newMatchRouter(h)

	svc.On("Create", mock.Anything, mock.Anything).Return(nil, errors.New("home team not found"))

	body := map[string]interface{}{"match_date": "2025-05-10", "match_time": "19:00", "home_team_id": 99, "away_team_id": 2}
	w := doRequest(router, "POST", "/matches", body)

	assert.Equal(t, http.StatusNotFound, w.Code)
}

// ─── GetAll ───────────────────────────────────────────────────────────────────

func TestMatchHandler_GetAll_Success(t *testing.T) {
	svc := new(mocks.MockMatchService)
	h := handlers.NewMatchHandler(svc)
	router := newMatchRouter(h)

	svc.On("GetAll", mock.Anything, mock.Anything, mock.Anything, mock.Anything, mock.Anything).Return([]*entities.Match{sampleMatchEntity()}, int64(1), nil)

	w := doRequest(router, "GET", "/matches", nil)

	assert.Equal(t, http.StatusOK, w.Code)
}

func TestMatchHandler_GetAll_ServiceError(t *testing.T) {
	svc := new(mocks.MockMatchService)
	h := handlers.NewMatchHandler(svc)
	router := newMatchRouter(h)

	svc.On("GetAll", mock.Anything, mock.Anything, mock.Anything, mock.Anything, mock.Anything).Return(nil, int64(0), errors.New("db error"))

	w := doRequest(router, "GET", "/matches", nil)

	assert.Equal(t, http.StatusInternalServerError, w.Code)
}

// ─── GetByID ──────────────────────────────────────────────────────────────────

func TestMatchHandler_GetByID_Success(t *testing.T) {
	svc := new(mocks.MockMatchService)
	h := handlers.NewMatchHandler(svc)
	router := newMatchRouter(h)

	svc.On("GetByID", mock.Anything, uint(1)).Return(sampleMatchEntity(), nil)

	w := doRequest(router, "GET", "/matches/1", nil)

	assert.Equal(t, http.StatusOK, w.Code)
}

func TestMatchHandler_GetByID_NotFound(t *testing.T) {
	svc := new(mocks.MockMatchService)
	h := handlers.NewMatchHandler(svc)
	router := newMatchRouter(h)

	svc.On("GetByID", mock.Anything, uint(99)).Return(nil, errors.New("match not found"))

	w := doRequest(router, "GET", "/matches/99", nil)

	assert.Equal(t, http.StatusNotFound, w.Code)
}

// ─── Update ───────────────────────────────────────────────────────────────────

func TestMatchHandler_Update_Success(t *testing.T) {
	svc := new(mocks.MockMatchService)
	h := handlers.NewMatchHandler(svc)
	router := newMatchRouter(h)

	svc.On("Update", mock.Anything, uint(1), mock.AnythingOfType("*models.UpdateMatchRequest")).Return(sampleMatchEntity(), nil)

	body := map[string]string{"match_date": "2025-06-01"}
	w := doRequest(router, "PUT", "/matches/1", body)

	assert.Equal(t, http.StatusOK, w.Code)
}

func TestMatchHandler_Update_Completed(t *testing.T) {
	svc := new(mocks.MockMatchService)
	h := handlers.NewMatchHandler(svc)
	router := newMatchRouter(h)

	svc.On("Update", mock.Anything, uint(1), mock.Anything).Return(nil, errors.New("cannot update a completed match schedule"))

	w := doRequest(router, "PUT", "/matches/1", map[string]string{"match_date": "2025-06-01"})

	assert.Equal(t, http.StatusBadRequest, w.Code)
}

// ─── Delete ───────────────────────────────────────────────────────────────────

func TestMatchHandler_Delete_Success(t *testing.T) {
	svc := new(mocks.MockMatchService)
	h := handlers.NewMatchHandler(svc)
	router := newMatchRouter(h)

	svc.On("Delete", mock.Anything, uint(1)).Return(nil)

	w := doRequest(router, "DELETE", "/matches/1", nil)

	assert.Equal(t, http.StatusOK, w.Code)
}

func TestMatchHandler_Delete_NotFound(t *testing.T) {
	svc := new(mocks.MockMatchService)
	h := handlers.NewMatchHandler(svc)
	router := newMatchRouter(h)

	svc.On("Delete", mock.Anything, uint(99)).Return(errors.New("match not found"))

	w := doRequest(router, "DELETE", "/matches/99", nil)

	assert.Equal(t, http.StatusNotFound, w.Code)
}

// ─── ReportResult ─────────────────────────────────────────────────────────────

func TestMatchHandler_ReportResult_Success(t *testing.T) {
	svc := new(mocks.MockMatchService)
	h := handlers.NewMatchHandler(svc)
	router := newMatchRouter(h)

	svc.On("ReportResult", mock.Anything, uint(1), mock.AnythingOfType("*models.MatchResultRequest")).
		Return(sampleMatchResultResponse(), nil)

	body := map[string]interface{}{
		"home_score": 2,
		"away_score": 1,
		"goals": []map[string]interface{}{
			{"player_id": 10, "minute": 45},
			{"player_id": 10, "minute": 80},
		},
	}
	w := doRequest(router, "POST", "/matches/1/result", body)

	assert.Equal(t, http.StatusOK, w.Code)
	resp := parseResponse(t, w)
	assert.Equal(t, "success", resp.Status)
	svc.AssertExpectations(t)
}

func TestMatchHandler_ReportResult_ScoreMismatch(t *testing.T) {
	svc := new(mocks.MockMatchService)
	h := handlers.NewMatchHandler(svc)
	router := newMatchRouter(h)

	svc.On("ReportResult", mock.Anything, uint(1), mock.Anything).
		Return(nil, errors.New("home_score (2) does not match number of goals by home team players (1)"))

	body := map[string]interface{}{"home_score": 2, "away_score": 0, "goals": []map[string]interface{}{{"player_id": 10, "minute": 45}}}
	w := doRequest(router, "POST", "/matches/1/result", body)

	assert.Equal(t, http.StatusBadRequest, w.Code)
}

func TestMatchHandler_ReportResult_MatchNotFound(t *testing.T) {
	svc := new(mocks.MockMatchService)
	h := handlers.NewMatchHandler(svc)
	router := newMatchRouter(h)

	svc.On("ReportResult", mock.Anything, uint(99), mock.Anything).
		Return(nil, errors.New("match not found"))

	body := map[string]interface{}{"home_score": 0, "away_score": 0, "goals": []interface{}{}}
	w := doRequest(router, "POST", "/matches/99/result", body)

	assert.Equal(t, http.StatusNotFound, w.Code)
}

// ─── GetResult ────────────────────────────────────────────────────────────────

func TestMatchHandler_GetResult_Success(t *testing.T) {
	svc := new(mocks.MockMatchService)
	h := handlers.NewMatchHandler(svc)
	router := newMatchRouter(h)

	svc.On("GetResult", mock.Anything, uint(1)).Return(sampleMatchResultResponse(), nil)

	w := doRequest(router, "GET", "/matches/1/result", nil)

	assert.Equal(t, http.StatusOK, w.Code)
}

func TestMatchHandler_GetResult_NotFound(t *testing.T) {
	svc := new(mocks.MockMatchService)
	h := handlers.NewMatchHandler(svc)
	router := newMatchRouter(h)

	svc.On("GetResult", mock.Anything, uint(1)).Return(nil, errors.New("match result not found"))

	w := doRequest(router, "GET", "/matches/1/result", nil)

	assert.Equal(t, http.StatusNotFound, w.Code)
}
