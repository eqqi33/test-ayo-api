package handlers_test

import (
	"errors"
	"net/http"
	"testing"

	"test-ayo/internal/handlers"
	"test-ayo/internal/mocks"
	"test-ayo/internal/models"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
)

func newReportRouter(h *handlers.ReportHandler) *gin.Engine {
	r := gin.New()
	r.GET("/reports/matches", h.GetAll)
	r.GET("/reports/matches/:id", h.GetByMatchID)
	return r
}

func sampleMatchReport(id uint) *models.MatchReportResponse {
	return &models.MatchReportResponse{
		MatchID:           id,
		MatchDate:         "2025-05-10",
		MatchTime:         "19:00",
		HomeTeam:          "Home FC",
		AwayTeam:          "Away FC",
		HomeScore:         2,
		AwayScore:         1,
		MatchStatus:       "Tim Home Menang",
		TopScorers:        []models.TopScorerResponse{},
		HomeTeamTotalWins: 3,
		AwayTeamTotalWins: 1,
		Goals:             []models.GoalResponse{},
	}
}

// ─── GetAll ───────────────────────────────────────────────────────────────────

func TestReportHandler_GetAll_Success(t *testing.T) {
	svc := new(mocks.MockReportService)
	h := handlers.NewReportHandler(svc)
	router := newReportRouter(h)

	reports := []*models.MatchReportResponse{sampleMatchReport(1), sampleMatchReport(2)}
	svc.On("GetMatchReports", mock.Anything, mock.Anything, mock.Anything).Return(reports, int64(2), nil)

	w := doRequest(router, "GET", "/reports/matches", nil)

	assert.Equal(t, http.StatusOK, w.Code)
	resp := parseResponse(t, w)
	assert.Equal(t, "success", resp.Status)
	svc.AssertExpectations(t)
}

func TestReportHandler_GetAll_ServiceError(t *testing.T) {
	svc := new(mocks.MockReportService)
	h := handlers.NewReportHandler(svc)
	router := newReportRouter(h)

	svc.On("GetMatchReports", mock.Anything, mock.Anything, mock.Anything).Return(nil, int64(0), errors.New("db error"))

	w := doRequest(router, "GET", "/reports/matches", nil)

	assert.Equal(t, http.StatusInternalServerError, w.Code)
}

func TestReportHandler_GetAll_EmptyList(t *testing.T) {
	svc := new(mocks.MockReportService)
	h := handlers.NewReportHandler(svc)
	router := newReportRouter(h)

	svc.On("GetMatchReports", mock.Anything, mock.Anything, mock.Anything).Return([]*models.MatchReportResponse{}, int64(0), nil)

	w := doRequest(router, "GET", "/reports/matches", nil)

	assert.Equal(t, http.StatusOK, w.Code)
}

// ─── GetByMatchID ─────────────────────────────────────────────────────────────

func TestReportHandler_GetByMatchID_Success(t *testing.T) {
	svc := new(mocks.MockReportService)
	h := handlers.NewReportHandler(svc)
	router := newReportRouter(h)

	svc.On("GetMatchReport", mock.Anything, uint(1)).Return(sampleMatchReport(1), nil)

	w := doRequest(router, "GET", "/reports/matches/1", nil)

	assert.Equal(t, http.StatusOK, w.Code)
	resp := parseResponse(t, w)
	assert.Equal(t, "success", resp.Status)
	svc.AssertExpectations(t)
}

func TestReportHandler_GetByMatchID_InvalidID(t *testing.T) {
	svc := new(mocks.MockReportService)
	h := handlers.NewReportHandler(svc)
	router := newReportRouter(h)

	w := doRequest(router, "GET", "/reports/matches/abc", nil)

	assert.Equal(t, http.StatusBadRequest, w.Code)
}

func TestReportHandler_GetByMatchID_NotFound(t *testing.T) {
	svc := new(mocks.MockReportService)
	h := handlers.NewReportHandler(svc)
	router := newReportRouter(h)

	svc.On("GetMatchReport", mock.Anything, uint(99)).Return(nil, errors.New("match not found"))

	w := doRequest(router, "GET", "/reports/matches/99", nil)

	assert.Equal(t, http.StatusNotFound, w.Code)
}

func TestReportHandler_GetByMatchID_ResultNotReported(t *testing.T) {
	svc := new(mocks.MockReportService)
	h := handlers.NewReportHandler(svc)
	router := newReportRouter(h)

	svc.On("GetMatchReport", mock.Anything, uint(5)).Return(nil, errors.New("match result not reported yet"))

	w := doRequest(router, "GET", "/reports/matches/5", nil)

	assert.Equal(t, http.StatusNotFound, w.Code)
}
