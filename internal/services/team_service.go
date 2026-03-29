package services

import (
	"context"
	"errors"
	"fmt"

	"test-ayo/internal/domain/entities"
	domainrepo "test-ayo/internal/domain/repositories"
	"test-ayo/internal/models"
)

type TeamService interface {
	Create(ctx context.Context, req *models.CreateTeamRequest) (*entities.Team, error)
	GetAll(ctx context.Context, offset, limit int, search string) ([]*entities.Team, int64, error)
	GetByID(ctx context.Context, id uint) (*entities.Team, error)
	Update(ctx context.Context, id uint, req *models.UpdateTeamRequest) (*entities.Team, error)
	Delete(ctx context.Context, id uint) error
}

type teamService struct {
	teamRepo domainrepo.TeamRepository
}

func NewTeamService(teamRepo domainrepo.TeamRepository) TeamService {
	return &teamService{teamRepo: teamRepo}
}

func (s *teamService) Create(ctx context.Context, req *models.CreateTeamRequest) (*entities.Team, error) {
	existing, err := s.teamRepo.FindByName(ctx, req.Name)
	if err == nil && existing != nil {
		return nil, errors.New("team name already exists")
	}

	team := &entities.Team{
		Name:        req.Name,
		Logo:        req.Logo,
		YearFounded: req.YearFounded,
		Address:     req.Address,
		City:        req.City,
	}

	if err := s.teamRepo.Create(ctx, team); err != nil {
		return nil, fmt.Errorf("failed to create team: %w", err)
	}

	return team, nil
}

func (s *teamService) GetAll(ctx context.Context, offset, limit int, search string) ([]*entities.Team, int64, error) {
	return s.teamRepo.FindAll(ctx, offset, limit, search)
}

func (s *teamService) GetByID(ctx context.Context, id uint) (*entities.Team, error) {
	team, err := s.teamRepo.FindByID(ctx, id)
	if err != nil {
		return nil, errors.New("team not found")
	}
	return team, nil
}

func (s *teamService) Update(ctx context.Context, id uint, req *models.UpdateTeamRequest) (*entities.Team, error) {
	team, err := s.teamRepo.FindByID(ctx, id)
	if err != nil {
		return nil, errors.New("team not found")
	}

	if req.Name != "" && req.Name != team.Name {
		existing, err := s.teamRepo.FindByName(ctx, req.Name)
		if err == nil && existing != nil {
			return nil, errors.New("team name already exists")
		}
		team.Name = req.Name
	}
	if req.Logo != "" {
		team.Logo = req.Logo
	}
	if req.YearFounded != 0 {
		team.YearFounded = req.YearFounded
	}
	if req.Address != "" {
		team.Address = req.Address
	}
	if req.City != "" {
		team.City = req.City
	}

	if err := s.teamRepo.Update(ctx, team); err != nil {
		return nil, fmt.Errorf("failed to update team: %w", err)
	}

	return s.teamRepo.FindByID(ctx, team.ID)
}

func (s *teamService) Delete(ctx context.Context, id uint) error {
	if _, err := s.teamRepo.FindByID(ctx, id); err != nil {
		return errors.New("team not found")
	}
	return s.teamRepo.Delete(ctx, id)
}
