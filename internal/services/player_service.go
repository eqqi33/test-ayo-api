package services

import (
	"context"
	"errors"
	"fmt"

	"test-ayo/internal/domain/entities"
	domainrepo "test-ayo/internal/domain/repositories"
	"test-ayo/internal/models"
)

type PlayerService interface {
	Create(ctx context.Context, teamID uint, req *models.CreatePlayerRequest) (*entities.Player, error)
	GetByTeam(ctx context.Context, teamID uint, offset, limit int, search, position string) ([]*entities.Player, int64, error)
	GetByID(ctx context.Context, id uint) (*entities.Player, error)
	Update(ctx context.Context, id uint, req *models.UpdatePlayerRequest) (*entities.Player, error)
	Delete(ctx context.Context, id uint) error
}

type playerService struct {
	playerRepo domainrepo.PlayerRepository
	teamRepo   domainrepo.TeamRepository
}

func NewPlayerService(playerRepo domainrepo.PlayerRepository, teamRepo domainrepo.TeamRepository) PlayerService {
	return &playerService{playerRepo: playerRepo, teamRepo: teamRepo}
}

func (s *playerService) Create(ctx context.Context, teamID uint, req *models.CreatePlayerRequest) (*entities.Player, error) {
	if _, err := s.teamRepo.FindByID(ctx, teamID); err != nil {
		return nil, errors.New("team not found")
	}

	if !entities.ValidPositions[req.Position] {
		return nil, fmt.Errorf("invalid position: must be one of penyerang, gelandang, bertahan, penjaga gawang")
	}

	existing, err := s.playerRepo.FindByTeamAndJersey(ctx, teamID, req.JerseyNumber, 0)
	if err == nil && existing != nil {
		return nil, fmt.Errorf("jersey number %d is already taken in this team", req.JerseyNumber)
	}

	player := &entities.Player{
		TeamID:       teamID,
		Name:         req.Name,
		Height:       req.Height,
		Weight:       req.Weight,
		Position:     req.Position,
		JerseyNumber: req.JerseyNumber,
	}

	if err := s.playerRepo.Create(ctx, player); err != nil {
		return nil, fmt.Errorf("failed to create player: %w", err)
	}

	return s.playerRepo.FindByID(ctx, player.ID)
}

func (s *playerService) GetByTeam(ctx context.Context, teamID uint, offset, limit int, search, position string) ([]*entities.Player, int64, error) {
	if _, err := s.teamRepo.FindByID(ctx, teamID); err != nil {
		return nil, 0, errors.New("team not found")
	}
	return s.playerRepo.FindByTeamID(ctx, teamID, offset, limit, search, position)
}

func (s *playerService) GetByID(ctx context.Context, id uint) (*entities.Player, error) {
	player, err := s.playerRepo.FindByID(ctx, id)
	if err != nil {
		return nil, errors.New("player not found")
	}
	return player, nil
}

func (s *playerService) Update(ctx context.Context, id uint, req *models.UpdatePlayerRequest) (*entities.Player, error) {
	player, err := s.playerRepo.FindByID(ctx, id)
	if err != nil {
		return nil, errors.New("player not found")
	}

	if req.Position != "" && !entities.ValidPositions[req.Position] {
		return nil, fmt.Errorf("invalid position: must be one of penyerang, gelandang, bertahan, penjaga gawang")
	}

	// Check jersey uniqueness if jersey number is being changed
	newJersey := player.JerseyNumber
	if req.JerseyNumber != 0 {
		newJersey = req.JerseyNumber
	}

	if newJersey != player.JerseyNumber {
		existing, err := s.playerRepo.FindByTeamAndJersey(ctx, player.TeamID, newJersey, player.ID)
		if err == nil && existing != nil {
			return nil, fmt.Errorf("jersey number %d is already taken in this team", newJersey)
		}
		player.JerseyNumber = newJersey
	}

	if req.Name != "" {
		player.Name = req.Name
	}
	if req.Height > 0 {
		player.Height = req.Height
	}
	if req.Weight > 0 {
		player.Weight = req.Weight
	}
	if req.Position != "" {
		player.Position = req.Position
	}

	if err := s.playerRepo.Update(ctx, player); err != nil {
		return nil, fmt.Errorf("failed to update player: %w", err)
	}

	return s.playerRepo.FindByID(ctx, player.ID)
}

func (s *playerService) Delete(ctx context.Context, id uint) error {
	if _, err := s.playerRepo.FindByID(ctx, id); err != nil {
		return errors.New("player not found")
	}
	return s.playerRepo.Delete(ctx, id)
}
