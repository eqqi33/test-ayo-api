package services_test

import (
	"context"
	"errors"
	"testing"

	"test-ayo/internal/domain/entities"
	"test-ayo/internal/mocks"
	"test-ayo/internal/models"
	"test-ayo/internal/services"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
)

// ─── Create ───────────────────────────────────────────────────────────────────

func TestPlayerService_Create_Success(t *testing.T) {
	playerRepo := new(mocks.MockPlayerRepository)
	teamRepo := new(mocks.MockTeamRepository)
	svc := services.NewPlayerService(playerRepo, teamRepo)

	ctx := context.Background()
	team := &entities.Team{ID: 1, Name: "Team A"}
	req := &models.CreatePlayerRequest{
		Name:         "Budi",
		Height:       175,
		Weight:       70,
		Position:     entities.PositionStriker,
		JerseyNumber: 9,
	}
	createdPlayer := &entities.Player{ID: 1, TeamID: 1, Name: "Budi", JerseyNumber: 9, Position: entities.PositionStriker}

	teamRepo.On("FindByID", ctx, uint(1)).Return(team, nil)
	playerRepo.On("FindByTeamAndJersey", ctx, uint(1), 9, uint(0)).Return(nil, errors.New("not found"))
	playerRepo.On("Create", ctx, mock.AnythingOfType("*entities.Player")).Return(nil)
	playerRepo.On("FindByID", ctx, uint(0)).Return(createdPlayer, nil)

	player, err := svc.Create(ctx, 1, req)

	assert.NoError(t, err)
	assert.Equal(t, "Budi", player.Name)
	teamRepo.AssertExpectations(t)
	playerRepo.AssertExpectations(t)
}

func TestPlayerService_Create_TeamNotFound(t *testing.T) {
	playerRepo := new(mocks.MockPlayerRepository)
	teamRepo := new(mocks.MockTeamRepository)
	svc := services.NewPlayerService(playerRepo, teamRepo)

	ctx := context.Background()
	teamRepo.On("FindByID", ctx, uint(99)).Return(nil, errors.New("not found"))

	req := &models.CreatePlayerRequest{Name: "Budi", Height: 175, Weight: 70, Position: entities.PositionStriker, JerseyNumber: 9}
	_, err := svc.Create(ctx, 99, req)

	assert.EqualError(t, err, "team not found")
}

func TestPlayerService_Create_InvalidPosition(t *testing.T) {
	playerRepo := new(mocks.MockPlayerRepository)
	teamRepo := new(mocks.MockTeamRepository)
	svc := services.NewPlayerService(playerRepo, teamRepo)

	ctx := context.Background()
	team := &entities.Team{ID: 1}
	teamRepo.On("FindByID", ctx, uint(1)).Return(team, nil)

	req := &models.CreatePlayerRequest{Name: "Budi", Height: 175, Weight: 70, Position: "invalid_pos", JerseyNumber: 9}
	_, err := svc.Create(ctx, 1, req)

	assert.Error(t, err)
	assert.Contains(t, err.Error(), "invalid position")
}

func TestPlayerService_Create_JerseyTaken(t *testing.T) {
	playerRepo := new(mocks.MockPlayerRepository)
	teamRepo := new(mocks.MockTeamRepository)
	svc := services.NewPlayerService(playerRepo, teamRepo)

	ctx := context.Background()
	team := &entities.Team{ID: 1}
	existing := &entities.Player{ID: 2, JerseyNumber: 9}
	teamRepo.On("FindByID", ctx, uint(1)).Return(team, nil)
	playerRepo.On("FindByTeamAndJersey", ctx, uint(1), 9, uint(0)).Return(existing, nil)

	req := &models.CreatePlayerRequest{Name: "Budi", Height: 175, Weight: 70, Position: entities.PositionStriker, JerseyNumber: 9}
	_, err := svc.Create(ctx, 1, req)

	assert.Error(t, err)
	assert.Contains(t, err.Error(), "already taken")
}

// ─── GetByTeam ────────────────────────────────────────────────────────────────

func TestPlayerService_GetByTeam_Success(t *testing.T) {
	playerRepo := new(mocks.MockPlayerRepository)
	teamRepo := new(mocks.MockTeamRepository)
	svc := services.NewPlayerService(playerRepo, teamRepo)

	ctx := context.Background()
	team := &entities.Team{ID: 1}
	players := []*entities.Player{{ID: 1, TeamID: 1}, {ID: 2, TeamID: 1}}
	teamRepo.On("FindByID", ctx, uint(1)).Return(team, nil)
	playerRepo.On("FindByTeamID", ctx, uint(1), 0, 20, "", "").Return(players, int64(2), nil)

	result, total, err := svc.GetByTeam(ctx, 1, 0, 20, "", "")

	assert.NoError(t, err)
	assert.Len(t, result, 2)
	assert.Equal(t, int64(2), total)
}

func TestPlayerService_GetByTeam_TeamNotFound(t *testing.T) {
	playerRepo := new(mocks.MockPlayerRepository)
	teamRepo := new(mocks.MockTeamRepository)
	svc := services.NewPlayerService(playerRepo, teamRepo)

	ctx := context.Background()
	teamRepo.On("FindByID", ctx, uint(5)).Return(nil, errors.New("not found"))

	_, _, err := svc.GetByTeam(ctx, 5, 0, 20, "", "")

	assert.EqualError(t, err, "team not found")
}

// ─── GetByID ──────────────────────────────────────────────────────────────────

func TestPlayerService_GetByID_Success(t *testing.T) {
	playerRepo := new(mocks.MockPlayerRepository)
	teamRepo := new(mocks.MockTeamRepository)
	svc := services.NewPlayerService(playerRepo, teamRepo)

	ctx := context.Background()
	player := &entities.Player{ID: 3, Name: "Candra"}
	playerRepo.On("FindByID", ctx, uint(3)).Return(player, nil)

	result, err := svc.GetByID(ctx, 3)

	assert.NoError(t, err)
	assert.Equal(t, "Candra", result.Name)
}

func TestPlayerService_GetByID_NotFound(t *testing.T) {
	playerRepo := new(mocks.MockPlayerRepository)
	teamRepo := new(mocks.MockTeamRepository)
	svc := services.NewPlayerService(playerRepo, teamRepo)

	ctx := context.Background()
	playerRepo.On("FindByID", ctx, uint(99)).Return(nil, errors.New("not found"))

	_, err := svc.GetByID(ctx, 99)

	assert.EqualError(t, err, "player not found")
}

// ─── Update ───────────────────────────────────────────────────────────────────

func TestPlayerService_Update_Success(t *testing.T) {
	playerRepo := new(mocks.MockPlayerRepository)
	teamRepo := new(mocks.MockTeamRepository)
	svc := services.NewPlayerService(playerRepo, teamRepo)

	ctx := context.Background()
	player := &entities.Player{ID: 1, TeamID: 1, Name: "Old Name", JerseyNumber: 7, Position: entities.PositionStriker}
	updated := &entities.Player{ID: 1, TeamID: 1, Name: "New Name", JerseyNumber: 7, Position: entities.PositionMidfielder}
	req := &models.UpdatePlayerRequest{Name: "New Name", Position: entities.PositionMidfielder}

	playerRepo.On("FindByID", ctx, uint(1)).Return(player, nil).Once()
	playerRepo.On("Update", ctx, mock.AnythingOfType("*entities.Player")).Return(nil)
	playerRepo.On("FindByID", ctx, uint(1)).Return(updated, nil).Once()

	result, err := svc.Update(ctx, 1, req)

	assert.NoError(t, err)
	assert.Equal(t, "New Name", result.Name)
	playerRepo.AssertExpectations(t)
}

func TestPlayerService_Update_InvalidPosition(t *testing.T) {
	playerRepo := new(mocks.MockPlayerRepository)
	teamRepo := new(mocks.MockTeamRepository)
	svc := services.NewPlayerService(playerRepo, teamRepo)

	ctx := context.Background()
	player := &entities.Player{ID: 1, TeamID: 1, JerseyNumber: 7}
	playerRepo.On("FindByID", ctx, uint(1)).Return(player, nil)

	req := &models.UpdatePlayerRequest{Position: "not_valid"}
	_, err := svc.Update(ctx, 1, req)

	assert.Error(t, err)
	assert.Contains(t, err.Error(), "invalid position")
}

func TestPlayerService_Update_JerseyConflict(t *testing.T) {
	playerRepo := new(mocks.MockPlayerRepository)
	teamRepo := new(mocks.MockTeamRepository)
	svc := services.NewPlayerService(playerRepo, teamRepo)

	ctx := context.Background()
	player := &entities.Player{ID: 1, TeamID: 1, JerseyNumber: 7}
	conflict := &entities.Player{ID: 2, JerseyNumber: 10}
	playerRepo.On("FindByID", ctx, uint(1)).Return(player, nil)
	playerRepo.On("FindByTeamAndJersey", ctx, uint(1), 10, uint(1)).Return(conflict, nil)

	req := &models.UpdatePlayerRequest{JerseyNumber: 10}
	_, err := svc.Update(ctx, 1, req)

	assert.Error(t, err)
	assert.Contains(t, err.Error(), "already taken")
}

// ─── Delete ───────────────────────────────────────────────────────────────────

func TestPlayerService_Delete_Success(t *testing.T) {
	playerRepo := new(mocks.MockPlayerRepository)
	teamRepo := new(mocks.MockTeamRepository)
	svc := services.NewPlayerService(playerRepo, teamRepo)

	ctx := context.Background()
	player := &entities.Player{ID: 1}
	playerRepo.On("FindByID", ctx, uint(1)).Return(player, nil)
	playerRepo.On("Delete", ctx, uint(1)).Return(nil)

	err := svc.Delete(ctx, 1)

	assert.NoError(t, err)
	playerRepo.AssertExpectations(t)
}

func TestPlayerService_Delete_NotFound(t *testing.T) {
	playerRepo := new(mocks.MockPlayerRepository)
	teamRepo := new(mocks.MockTeamRepository)
	svc := services.NewPlayerService(playerRepo, teamRepo)

	ctx := context.Background()
	playerRepo.On("FindByID", ctx, uint(99)).Return(nil, errors.New("not found"))

	err := svc.Delete(ctx, 99)

	assert.EqualError(t, err, "player not found")
}
