package services_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"test-ayo/internal/domain/entities"
	"test-ayo/internal/mocks"
	"test-ayo/internal/services"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
)

func newCompletedMatch(id uint) *entities.Match {
	return &entities.Match{
		ID:         id,
		MatchDate:  time.Date(2025, 5, 1, 15, 0, 0, 0, time.UTC),
		HomeTeamID: 1,
		AwayTeamID: 2,
		Status:     entities.MatchStatusCompleted,
		HomeTeam:   entities.Team{ID: 1, Name: "Home FC"},
		AwayTeam:   entities.Team{ID: 2, Name: "Away FC"},
	}
}

// ─── GetMatchReports ──────────────────────────────────────────────────────────

func TestReportService_GetMatchReports_Success(t *testing.T) {
	matchRepo := new(mocks.MockMatchRepository)
	goalRepo := new(mocks.MockGoalRepository)
	svc := services.NewReportService(matchRepo, goalRepo)

	ctx := context.Background()
	match := newCompletedMatch(1)
	result := &entities.MatchResult{ID: 1, MatchID: 1, HomeScore: 2, AwayScore: 1}

	matchRepo.On("FindCompletedWithResults", ctx, 0, 20).Return([]*entities.Match{match}, int64(1), nil)
	matchRepo.On("FindByID", ctx, uint(1)).Return(match, nil)
	matchRepo.On("GetResultByMatchID", ctx, uint(1)).Return(result, nil)
	goalRepo.On("FindByMatchID", ctx, uint(1)).Return([]*entities.Goal{}, nil)
	goalRepo.On("GetTopScorersByMatch", ctx, uint(1)).Return([]entities.GoalStats{}, nil)
	matchRepo.On("CountTeamWins", ctx, uint(1), mock.AnythingOfType("time.Time")).Return(int64(3), nil)
	matchRepo.On("CountTeamWins", ctx, uint(2), mock.AnythingOfType("time.Time")).Return(int64(1), nil)

	reports, total, err := svc.GetMatchReports(ctx, 0, 20)

	assert.NoError(t, err)
	assert.Len(t, reports, 1)
	assert.Equal(t, int64(1), total)
	assert.Equal(t, "Home FC", reports[0].HomeTeam)
	assert.Equal(t, int64(3), reports[0].HomeTeamTotalWins)
}

func TestReportService_GetMatchReports_RepoFails(t *testing.T) {
	matchRepo := new(mocks.MockMatchRepository)
	goalRepo := new(mocks.MockGoalRepository)
	svc := services.NewReportService(matchRepo, goalRepo)

	ctx := context.Background()
	matchRepo.On("FindCompletedWithResults", ctx, 0, 20).Return(nil, int64(0), errors.New("db error"))

	_, _, err := svc.GetMatchReports(ctx, 0, 20)

	assert.Error(t, err)
}

func TestReportService_GetMatchReports_EmptyList(t *testing.T) {
	matchRepo := new(mocks.MockMatchRepository)
	goalRepo := new(mocks.MockGoalRepository)
	svc := services.NewReportService(matchRepo, goalRepo)

	ctx := context.Background()
	matchRepo.On("FindCompletedWithResults", ctx, 0, 20).Return([]*entities.Match{}, int64(0), nil)

	reports, total, err := svc.GetMatchReports(ctx, 0, 20)

	assert.NoError(t, err)
	assert.Empty(t, reports)
	assert.Equal(t, int64(0), total)
}

// ─── GetMatchReport ───────────────────────────────────────────────────────────

func TestReportService_GetMatchReport_Success(t *testing.T) {
	matchRepo := new(mocks.MockMatchRepository)
	goalRepo := new(mocks.MockGoalRepository)
	svc := services.NewReportService(matchRepo, goalRepo)

	ctx := context.Background()
	match := newCompletedMatch(1)
	result := &entities.MatchResult{ID: 1, MatchID: 1, HomeScore: 1, AwayScore: 1}
	topScorer := entities.GoalStats{PlayerID: 10, PlayerName: "Scorer", TeamName: "Home FC", GoalCount: 1}

	matchRepo.On("FindByID", ctx, uint(1)).Return(match, nil)
	matchRepo.On("GetResultByMatchID", ctx, uint(1)).Return(result, nil)
	goalRepo.On("FindByMatchID", ctx, uint(1)).Return([]*entities.Goal{}, nil)
	goalRepo.On("GetTopScorersByMatch", ctx, uint(1)).Return([]entities.GoalStats{topScorer}, nil)
	matchRepo.On("CountTeamWins", ctx, uint(1), mock.AnythingOfType("time.Time")).Return(int64(2), nil)
	matchRepo.On("CountTeamWins", ctx, uint(2), mock.AnythingOfType("time.Time")).Return(int64(2), nil)

	report, err := svc.GetMatchReport(ctx, 1)

	assert.NoError(t, err)
	assert.Equal(t, uint(1), report.MatchID)
	assert.Equal(t, "Draw", report.MatchStatus)
	assert.Len(t, report.TopScorers, 1)
	assert.Equal(t, "Scorer", report.TopScorers[0].PlayerName)
}

func TestReportService_GetMatchReport_MatchNotFound(t *testing.T) {
	matchRepo := new(mocks.MockMatchRepository)
	goalRepo := new(mocks.MockGoalRepository)
	svc := services.NewReportService(matchRepo, goalRepo)

	ctx := context.Background()
	matchRepo.On("FindByID", ctx, uint(99)).Return(nil, errors.New("not found"))

	_, err := svc.GetMatchReport(ctx, 99)

	assert.Error(t, err)
	assert.Contains(t, err.Error(), "match not found")
}

func TestReportService_GetMatchReport_ResultNotReported(t *testing.T) {
	matchRepo := new(mocks.MockMatchRepository)
	goalRepo := new(mocks.MockGoalRepository)
	svc := services.NewReportService(matchRepo, goalRepo)

	ctx := context.Background()
	match := newCompletedMatch(1)
	matchRepo.On("FindByID", ctx, uint(1)).Return(match, nil)
	matchRepo.On("GetResultByMatchID", ctx, uint(1)).Return(nil, errors.New("not found"))

	_, err := svc.GetMatchReport(ctx, 1)

	assert.Error(t, err)
	assert.Contains(t, err.Error(), "not reported")
}
