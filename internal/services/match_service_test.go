package services_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"test-ayo/internal/domain/entities"
	"test-ayo/internal/mocks"
	"test-ayo/internal/models"
	"test-ayo/internal/services"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
)

func newSampleMatch() *entities.Match {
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

// ─── Create ───────────────────────────────────────────────────────────────────

func TestMatchService_Create_Success(t *testing.T) {
	matchRepo := new(mocks.MockMatchRepository)
	teamRepo := new(mocks.MockTeamRepository)
	playerRepo := new(mocks.MockPlayerRepository)
	goalRepo := new(mocks.MockGoalRepository)
	svc := services.NewMatchService(matchRepo, teamRepo, playerRepo, goalRepo)

	ctx := context.Background()
	req := &models.CreateMatchRequest{
		MatchDate:  "2025-05-10",
		MatchTime:  "19:00",
		HomeTeamID: 1,
		AwayTeamID: 2,
	}
	match := newSampleMatch()
	teamRepo.On("FindByID", ctx, uint(1)).Return(&entities.Team{ID: 1}, nil)
	teamRepo.On("FindByID", ctx, uint(2)).Return(&entities.Team{ID: 2}, nil)
	matchRepo.On("Create", ctx, mock.AnythingOfType("*entities.Match")).Return(nil)
	matchRepo.On("FindByID", ctx, uint(0)).Return(match, nil)

	result, err := svc.Create(ctx, req)

	assert.NoError(t, err)
	assert.Equal(t, uint(1), result.HomeTeamID)
	assert.Equal(t, uint(2), result.AwayTeamID)
}

func TestMatchService_Create_SameTeam(t *testing.T) {
	matchRepo := new(mocks.MockMatchRepository)
	teamRepo := new(mocks.MockTeamRepository)
	playerRepo := new(mocks.MockPlayerRepository)
	goalRepo := new(mocks.MockGoalRepository)
	svc := services.NewMatchService(matchRepo, teamRepo, playerRepo, goalRepo)

	ctx := context.Background()
	req := &models.CreateMatchRequest{MatchDate: "2025-05-10", MatchTime: "19:00", HomeTeamID: 1, AwayTeamID: 1}

	_, err := svc.Create(ctx, req)

	assert.Error(t, err)
	assert.Contains(t, err.Error(), "must be different")
}

func TestMatchService_Create_InvalidDateFormat(t *testing.T) {
	matchRepo := new(mocks.MockMatchRepository)
	teamRepo := new(mocks.MockTeamRepository)
	playerRepo := new(mocks.MockPlayerRepository)
	goalRepo := new(mocks.MockGoalRepository)
	svc := services.NewMatchService(matchRepo, teamRepo, playerRepo, goalRepo)

	ctx := context.Background()
	req := &models.CreateMatchRequest{MatchDate: "not-a-date", MatchTime: "19:00", HomeTeamID: 1, AwayTeamID: 2}

	_, err := svc.Create(ctx, req)

	assert.Error(t, err)
	assert.Contains(t, err.Error(), "invalid match_date")
}

func TestMatchService_Create_HomeTeamNotFound(t *testing.T) {
	matchRepo := new(mocks.MockMatchRepository)
	teamRepo := new(mocks.MockTeamRepository)
	playerRepo := new(mocks.MockPlayerRepository)
	goalRepo := new(mocks.MockGoalRepository)
	svc := services.NewMatchService(matchRepo, teamRepo, playerRepo, goalRepo)

	ctx := context.Background()
	req := &models.CreateMatchRequest{MatchDate: "2025-05-10", MatchTime: "19:00", HomeTeamID: 99, AwayTeamID: 2}
	teamRepo.On("FindByID", ctx, uint(99)).Return(nil, errors.New("not found"))

	_, err := svc.Create(ctx, req)

	assert.EqualError(t, err, "home team not found")
}

// ─── GetAll ───────────────────────────────────────────────────────────────────

func TestMatchService_GetAll_Success(t *testing.T) {
	matchRepo := new(mocks.MockMatchRepository)
	teamRepo := new(mocks.MockTeamRepository)
	playerRepo := new(mocks.MockPlayerRepository)
	goalRepo := new(mocks.MockGoalRepository)
	svc := services.NewMatchService(matchRepo, teamRepo, playerRepo, goalRepo)

	ctx := context.Background()
	matches := []*entities.Match{newSampleMatch(), {ID: 2, HomeTeamID: 3, AwayTeamID: 4, Status: entities.MatchStatusScheduled}}
	matchRepo.On("FindAll", ctx, 0, 20, "", "").Return(matches, int64(2), nil)

	result, total, err := svc.GetAll(ctx, 0, 20, "", "")

	assert.NoError(t, err)
	assert.Equal(t, int64(2), total)
	assert.Len(t, result, 2)
}

// ─── GetByID ──────────────────────────────────────────────────────────────────

func TestMatchService_GetByID_Success(t *testing.T) {
	matchRepo := new(mocks.MockMatchRepository)
	teamRepo := new(mocks.MockTeamRepository)
	playerRepo := new(mocks.MockPlayerRepository)
	goalRepo := new(mocks.MockGoalRepository)
	svc := services.NewMatchService(matchRepo, teamRepo, playerRepo, goalRepo)

	ctx := context.Background()
	match := newSampleMatch()
	matchRepo.On("FindByID", ctx, uint(1)).Return(match, nil)

	result, err := svc.GetByID(ctx, 1)

	assert.NoError(t, err)
	assert.Equal(t, uint(1), result.ID)
}

func TestMatchService_GetByID_NotFound(t *testing.T) {
	matchRepo := new(mocks.MockMatchRepository)
	teamRepo := new(mocks.MockTeamRepository)
	playerRepo := new(mocks.MockPlayerRepository)
	goalRepo := new(mocks.MockGoalRepository)
	svc := services.NewMatchService(matchRepo, teamRepo, playerRepo, goalRepo)

	ctx := context.Background()
	matchRepo.On("FindByID", ctx, uint(99)).Return(nil, errors.New("not found"))

	_, err := svc.GetByID(ctx, 99)

	assert.EqualError(t, err, "match not found")
}

// ─── Update ───────────────────────────────────────────────────────────────────

func TestMatchService_Update_CannotUpdateCompleted(t *testing.T) {
	matchRepo := new(mocks.MockMatchRepository)
	teamRepo := new(mocks.MockTeamRepository)
	playerRepo := new(mocks.MockPlayerRepository)
	goalRepo := new(mocks.MockGoalRepository)
	svc := services.NewMatchService(matchRepo, teamRepo, playerRepo, goalRepo)

	ctx := context.Background()
	match := newSampleMatch()
	match.Status = entities.MatchStatusCompleted
	matchRepo.On("FindByID", ctx, uint(1)).Return(match, nil)

	req := &models.UpdateMatchRequest{MatchDate: "2025-06-01"}
	_, err := svc.Update(ctx, 1, req)

	assert.Error(t, err)
	assert.Contains(t, err.Error(), "cannot update")
}

func TestMatchService_Update_Success(t *testing.T) {
	matchRepo := new(mocks.MockMatchRepository)
	teamRepo := new(mocks.MockTeamRepository)
	playerRepo := new(mocks.MockPlayerRepository)
	goalRepo := new(mocks.MockGoalRepository)
	svc := services.NewMatchService(matchRepo, teamRepo, playerRepo, goalRepo)

	ctx := context.Background()
	match := newSampleMatch()
	updatedMatch := newSampleMatch()
	updatedMatch.MatchDate = time.Date(2025, 6, 1, 19, 0, 0, 0, time.UTC)

	matchRepo.On("FindByID", ctx, uint(1)).Return(match, nil).Once()
	matchRepo.On("Update", ctx, mock.AnythingOfType("*entities.Match")).Return(nil)
	matchRepo.On("FindByID", ctx, uint(1)).Return(updatedMatch, nil).Once()

	req := &models.UpdateMatchRequest{MatchDate: "2025-06-01"}
	result, err := svc.Update(ctx, 1, req)

	assert.NoError(t, err)
	assert.Equal(t, uint(1), result.ID)
}

// ─── Delete ───────────────────────────────────────────────────────────────────

func TestMatchService_Delete_Success(t *testing.T) {
	matchRepo := new(mocks.MockMatchRepository)
	teamRepo := new(mocks.MockTeamRepository)
	playerRepo := new(mocks.MockPlayerRepository)
	goalRepo := new(mocks.MockGoalRepository)
	svc := services.NewMatchService(matchRepo, teamRepo, playerRepo, goalRepo)

	ctx := context.Background()
	match := newSampleMatch()
	matchRepo.On("FindByID", ctx, uint(1)).Return(match, nil)
	matchRepo.On("Delete", ctx, uint(1)).Return(nil)

	err := svc.Delete(ctx, 1)

	assert.NoError(t, err)
}

func TestMatchService_Delete_NotFound(t *testing.T) {
	matchRepo := new(mocks.MockMatchRepository)
	teamRepo := new(mocks.MockTeamRepository)
	playerRepo := new(mocks.MockPlayerRepository)
	goalRepo := new(mocks.MockGoalRepository)
	svc := services.NewMatchService(matchRepo, teamRepo, playerRepo, goalRepo)

	ctx := context.Background()
	matchRepo.On("FindByID", ctx, uint(99)).Return(nil, errors.New("not found"))

	err := svc.Delete(ctx, 99)

	assert.EqualError(t, err, "match not found")
}

// ─── ReportResult ─────────────────────────────────────────────────────────────

func TestMatchService_ReportResult_Success(t *testing.T) {
	matchRepo := new(mocks.MockMatchRepository)
	teamRepo := new(mocks.MockTeamRepository)
	playerRepo := new(mocks.MockPlayerRepository)
	goalRepo := new(mocks.MockGoalRepository)
	svc := services.NewMatchService(matchRepo, teamRepo, playerRepo, goalRepo)

	ctx := context.Background()
	match := newSampleMatch()
	homePlayer := &entities.Player{ID: 10, TeamID: 1, Name: "Striker A", Team: entities.Team{ID: 1, Name: "Home FC"}}
	req := &models.MatchResultRequest{
		HomeScore: 1,
		AwayScore: 0,
		Goals:     []models.GoalRequest{{PlayerID: 10, Minute: 45}},
	}
	goal := &entities.Goal{ID: 1, MatchID: 1, PlayerID: 10, Minute: 45, Player: *homePlayer}

	matchRepo.On("FindByID", ctx, uint(1)).Return(match, nil)
	playerRepo.On("FindByID", ctx, uint(10)).Return(homePlayer, nil)
	goalRepo.On("SoftDeleteByMatchID", ctx, uint(1)).Return(nil)
	goalRepo.On("CreateBatch", ctx, mock.AnythingOfType("[]*entities.Goal")).Return(nil)
	matchRepo.On("GetResultByMatchID", ctx, uint(1)).Return(nil, errors.New("not found"))
	matchRepo.On("CreateResult", ctx, mock.AnythingOfType("*entities.MatchResult")).Return(nil)
	matchRepo.On("Update", ctx, mock.AnythingOfType("*entities.Match")).Return(nil)
	goalRepo.On("FindByMatchID", ctx, uint(1)).Return([]*entities.Goal{goal}, nil)

	result, err := svc.ReportResult(ctx, 1, req)

	assert.NoError(t, err)
	assert.Equal(t, 1, result.HomeScore)
	assert.Equal(t, 0, result.AwayScore)
	assert.Equal(t, entities.ResultHomeWin, result.FinalStatus)
	assert.Len(t, result.Goals, 1)
}

func TestMatchService_ReportResult_ScoreMismatch(t *testing.T) {
	matchRepo := new(mocks.MockMatchRepository)
	teamRepo := new(mocks.MockTeamRepository)
	playerRepo := new(mocks.MockPlayerRepository)
	goalRepo := new(mocks.MockGoalRepository)
	svc := services.NewMatchService(matchRepo, teamRepo, playerRepo, goalRepo)

	ctx := context.Background()
	match := newSampleMatch()
	homePlayer := &entities.Player{ID: 10, TeamID: 1, Name: "Striker A"}
	// Says home_score=2 but only 1 home goal
	req := &models.MatchResultRequest{
		HomeScore: 2,
		AwayScore: 0,
		Goals:     []models.GoalRequest{{PlayerID: 10, Minute: 45}},
	}

	matchRepo.On("FindByID", ctx, uint(1)).Return(match, nil)
	playerRepo.On("FindByID", ctx, uint(10)).Return(homePlayer, nil)

	_, err := svc.ReportResult(ctx, 1, req)

	assert.Error(t, err)
	assert.Contains(t, err.Error(), "does not match")
}

func TestMatchService_ReportResult_PlayerNotInMatch(t *testing.T) {
	matchRepo := new(mocks.MockMatchRepository)
	teamRepo := new(mocks.MockTeamRepository)
	playerRepo := new(mocks.MockPlayerRepository)
	goalRepo := new(mocks.MockGoalRepository)
	svc := services.NewMatchService(matchRepo, teamRepo, playerRepo, goalRepo)

	ctx := context.Background()
	match := newSampleMatch()
	// Player belongs to team 3, not home(1) or away(2)
	outsidePlayer := &entities.Player{ID: 99, TeamID: 3, Name: "Outsider"}
	req := &models.MatchResultRequest{
		HomeScore: 1,
		AwayScore: 0,
		Goals:     []models.GoalRequest{{PlayerID: 99, Minute: 45}},
	}

	matchRepo.On("FindByID", ctx, uint(1)).Return(match, nil)
	playerRepo.On("FindByID", ctx, uint(99)).Return(outsidePlayer, nil)

	_, err := svc.ReportResult(ctx, 1, req)

	assert.Error(t, err)
	assert.Contains(t, err.Error(), "does not belong")
}

// ─── GetResult ────────────────────────────────────────────────────────────────

func TestMatchService_GetResult_Success(t *testing.T) {
	matchRepo := new(mocks.MockMatchRepository)
	teamRepo := new(mocks.MockTeamRepository)
	playerRepo := new(mocks.MockPlayerRepository)
	goalRepo := new(mocks.MockGoalRepository)
	svc := services.NewMatchService(matchRepo, teamRepo, playerRepo, goalRepo)

	ctx := context.Background()
	match := newSampleMatch()
	match.Status = entities.MatchStatusCompleted
	result := &entities.MatchResult{ID: 1, MatchID: 1, HomeScore: 2, AwayScore: 1}

	matchRepo.On("FindByID", ctx, uint(1)).Return(match, nil)
	matchRepo.On("GetResultByMatchID", ctx, uint(1)).Return(result, nil)
	goalRepo.On("FindByMatchID", ctx, uint(1)).Return([]*entities.Goal{}, nil)

	resp, err := svc.GetResult(ctx, 1)

	assert.NoError(t, err)
	assert.Equal(t, 2, resp.HomeScore)
	assert.Equal(t, entities.ResultHomeWin, resp.FinalStatus)
}

func TestMatchService_GetResult_NotReported(t *testing.T) {
	matchRepo := new(mocks.MockMatchRepository)
	teamRepo := new(mocks.MockTeamRepository)
	playerRepo := new(mocks.MockPlayerRepository)
	goalRepo := new(mocks.MockGoalRepository)
	svc := services.NewMatchService(matchRepo, teamRepo, playerRepo, goalRepo)

	ctx := context.Background()
	match := newSampleMatch()
	matchRepo.On("FindByID", ctx, uint(1)).Return(match, nil)
	matchRepo.On("GetResultByMatchID", ctx, uint(1)).Return(nil, errors.New("not found"))

	_, err := svc.GetResult(ctx, 1)

	assert.Error(t, err)
	assert.Contains(t, err.Error(), "not been reported")
}
