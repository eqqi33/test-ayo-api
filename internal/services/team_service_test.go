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

func TestTeamService_Create_Success(t *testing.T) {
	teamRepo := new(mocks.MockTeamRepository)
	svc := services.NewTeamService(teamRepo)

	ctx := context.Background()
	req := &models.CreateTeamRequest{
		Name:        "Persija Jakarta",
		YearFounded: 1928,
		Address:     "Jl. Sudirman No.1",
		City:        "Jakarta",
	}

	teamRepo.On("FindByName", ctx, "Persija Jakarta").Return(nil, errors.New("not found"))
	teamRepo.On("Create", ctx, mock.AnythingOfType("*entities.Team")).Return(nil)

	team, err := svc.Create(ctx, req)

	assert.NoError(t, err)
	assert.Equal(t, "Persija Jakarta", team.Name)
	assert.Equal(t, 1928, team.YearFounded)
	teamRepo.AssertExpectations(t)
}

func TestTeamService_Create_NameAlreadyExists(t *testing.T) {
	teamRepo := new(mocks.MockTeamRepository)
	svc := services.NewTeamService(teamRepo)

	ctx := context.Background()
	existing := &entities.Team{ID: 1, Name: "Persija Jakarta"}
	req := &models.CreateTeamRequest{Name: "Persija Jakarta", YearFounded: 1928, Address: "Jl. A", City: "Jakarta"}

	teamRepo.On("FindByName", ctx, "Persija Jakarta").Return(existing, nil)

	_, err := svc.Create(ctx, req)

	assert.EqualError(t, err, "team name already exists")
}

func TestTeamService_Create_RepoFails(t *testing.T) {
	teamRepo := new(mocks.MockTeamRepository)
	svc := services.NewTeamService(teamRepo)

	ctx := context.Background()
	req := &models.CreateTeamRequest{Name: "New Team", YearFounded: 2000, Address: "Jl. B", City: "Bandung"}

	teamRepo.On("FindByName", ctx, "New Team").Return(nil, errors.New("not found"))
	teamRepo.On("Create", ctx, mock.AnythingOfType("*entities.Team")).Return(errors.New("db error"))

	_, err := svc.Create(ctx, req)

	assert.Error(t, err)
	assert.Contains(t, err.Error(), "failed to create team")
}

// ─── GetAll ───────────────────────────────────────────────────────────────────

func TestTeamService_GetAll_Success(t *testing.T) {
	teamRepo := new(mocks.MockTeamRepository)
	svc := services.NewTeamService(teamRepo)

	ctx := context.Background()
	teams := []*entities.Team{
		{ID: 1, Name: "Team A"},
		{ID: 2, Name: "Team B"},
	}
	teamRepo.On("FindAll", ctx, 0, 20, "").Return(teams, int64(2), nil)

	result, total, err := svc.GetAll(ctx, 0, 20, "")

	assert.NoError(t, err)
	assert.Len(t, result, 2)
	assert.Equal(t, int64(2), total)
}

func TestTeamService_GetAll_RepoFails(t *testing.T) {
	teamRepo := new(mocks.MockTeamRepository)
	svc := services.NewTeamService(teamRepo)

	ctx := context.Background()
	teamRepo.On("FindAll", ctx, 0, 20, "").Return(nil, int64(0), errors.New("db error"))

	_, _, err := svc.GetAll(ctx, 0, 20, "")

	assert.Error(t, err)
}

// ─── GetByID ──────────────────────────────────────────────────────────────────

func TestTeamService_GetByID_Success(t *testing.T) {
	teamRepo := new(mocks.MockTeamRepository)
	svc := services.NewTeamService(teamRepo)

	ctx := context.Background()
	team := &entities.Team{ID: 1, Name: "Team A"}
	teamRepo.On("FindByID", ctx, uint(1)).Return(team, nil)

	result, err := svc.GetByID(ctx, 1)

	assert.NoError(t, err)
	assert.Equal(t, uint(1), result.ID)
}

func TestTeamService_GetByID_NotFound(t *testing.T) {
	teamRepo := new(mocks.MockTeamRepository)
	svc := services.NewTeamService(teamRepo)

	ctx := context.Background()
	teamRepo.On("FindByID", ctx, uint(99)).Return(nil, errors.New("not found"))

	_, err := svc.GetByID(ctx, 99)

	assert.EqualError(t, err, "team not found")
}

// ─── Update ───────────────────────────────────────────────────────────────────

func TestTeamService_Update_Success(t *testing.T) {
	teamRepo := new(mocks.MockTeamRepository)
	svc := services.NewTeamService(teamRepo)

	ctx := context.Background()
	existing := &entities.Team{ID: 1, Name: "Old Name", City: "Jakarta"}
	updated := &entities.Team{ID: 1, Name: "New Name", City: "Surabaya"}
	req := &models.UpdateTeamRequest{Name: "New Name", City: "Surabaya"}

	teamRepo.On("FindByID", ctx, uint(1)).Return(existing, nil).Once()
	teamRepo.On("FindByName", ctx, "New Name").Return(nil, errors.New("not found"))
	teamRepo.On("Update", ctx, mock.AnythingOfType("*entities.Team")).Return(nil)
	teamRepo.On("FindByID", ctx, uint(1)).Return(updated, nil).Once()

	result, err := svc.Update(ctx, 1, req)

	assert.NoError(t, err)
	assert.Equal(t, "New Name", result.Name)
	teamRepo.AssertExpectations(t)
}

func TestTeamService_Update_NotFound(t *testing.T) {
	teamRepo := new(mocks.MockTeamRepository)
	svc := services.NewTeamService(teamRepo)

	ctx := context.Background()
	teamRepo.On("FindByID", ctx, uint(99)).Return(nil, errors.New("not found"))

	_, err := svc.Update(ctx, 99, &models.UpdateTeamRequest{City: "Jakarta"})

	assert.EqualError(t, err, "team not found")
}

func TestTeamService_Update_NameConflict(t *testing.T) {
	teamRepo := new(mocks.MockTeamRepository)
	svc := services.NewTeamService(teamRepo)

	ctx := context.Background()
	existing := &entities.Team{ID: 1, Name: "Team A"}
	conflict := &entities.Team{ID: 2, Name: "Team B"}
	req := &models.UpdateTeamRequest{Name: "Team B"}

	teamRepo.On("FindByID", ctx, uint(1)).Return(existing, nil)
	teamRepo.On("FindByName", ctx, "Team B").Return(conflict, nil)

	_, err := svc.Update(ctx, 1, req)

	assert.EqualError(t, err, "team name already exists")
}

// ─── Delete ───────────────────────────────────────────────────────────────────

func TestTeamService_Delete_Success(t *testing.T) {
	teamRepo := new(mocks.MockTeamRepository)
	svc := services.NewTeamService(teamRepo)

	ctx := context.Background()
	team := &entities.Team{ID: 1, Name: "Team A"}
	teamRepo.On("FindByID", ctx, uint(1)).Return(team, nil)
	teamRepo.On("Delete", ctx, uint(1)).Return(nil)

	err := svc.Delete(ctx, 1)

	assert.NoError(t, err)
	teamRepo.AssertExpectations(t)
}

func TestTeamService_Delete_NotFound(t *testing.T) {
	teamRepo := new(mocks.MockTeamRepository)
	svc := services.NewTeamService(teamRepo)

	ctx := context.Background()
	teamRepo.On("FindByID", ctx, uint(99)).Return(nil, errors.New("not found"))

	err := svc.Delete(ctx, 99)

	assert.EqualError(t, err, "team not found")
}
