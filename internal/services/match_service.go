package services

import (
	"context"
	"errors"
	"fmt"
	"time"

	"test-ayo/internal/domain/entities"
	domainrepo "test-ayo/internal/domain/repositories"
	"test-ayo/internal/models"
)

type MatchService interface {
	Create(ctx context.Context, req *models.CreateMatchRequest) (*entities.Match, error)
	GetAll(ctx context.Context, offset, limit int, status, search string) ([]*entities.Match, int64, error)
	GetByID(ctx context.Context, id uint) (*entities.Match, error)
	Update(ctx context.Context, id uint, req *models.UpdateMatchRequest) (*entities.Match, error)
	Delete(ctx context.Context, id uint) error
	ReportResult(ctx context.Context, matchID uint, req *models.MatchResultRequest) (*models.MatchResultResponse, error)
	GetResult(ctx context.Context, matchID uint) (*models.MatchResultResponse, error)
}

type matchService struct {
	matchRepo  domainrepo.MatchRepository
	teamRepo   domainrepo.TeamRepository
	playerRepo domainrepo.PlayerRepository
	goalRepo   domainrepo.GoalRepository
}

func NewMatchService(
	matchRepo domainrepo.MatchRepository,
	teamRepo domainrepo.TeamRepository,
	playerRepo domainrepo.PlayerRepository,
	goalRepo domainrepo.GoalRepository,
) MatchService {
	return &matchService{
		matchRepo:  matchRepo,
		teamRepo:   teamRepo,
		playerRepo: playerRepo,
		goalRepo:   goalRepo,
	}
}

func (s *matchService) Create(ctx context.Context, req *models.CreateMatchRequest) (*entities.Match, error) {
	matchDate, err := time.Parse("2006-01-02 15:04", req.MatchDate+" "+req.MatchTime)
	if err != nil {
		return nil, errors.New("invalid match_date or match_time format. Use YYYY-MM-DD and HH:MM (e.g. \"2025-04-01\", \"19:00\")")
	}

	if req.HomeTeamID == req.AwayTeamID {
		return nil, errors.New("home team and away team must be different")
	}

	if _, err := s.teamRepo.FindByID(ctx, req.HomeTeamID); err != nil {
		return nil, errors.New("home team not found")
	}
	if _, err := s.teamRepo.FindByID(ctx, req.AwayTeamID); err != nil {
		return nil, errors.New("away team not found")
	}

	match := &entities.Match{
		MatchDate:  matchDate,
		HomeTeamID: req.HomeTeamID,
		AwayTeamID: req.AwayTeamID,
		Status:     entities.MatchStatusScheduled,
	}

	if err := s.matchRepo.Create(ctx, match); err != nil {
		return nil, fmt.Errorf("failed to create match: %w", err)
	}

	return s.matchRepo.FindByID(ctx, match.ID)
}

func (s *matchService) GetAll(ctx context.Context, offset, limit int, status, search string) ([]*entities.Match, int64, error) {
	return s.matchRepo.FindAll(ctx, offset, limit, status, search)
}

func (s *matchService) GetByID(ctx context.Context, id uint) (*entities.Match, error) {
	match, err := s.matchRepo.FindByID(ctx, id)
	if err != nil {
		return nil, errors.New("match not found")
	}
	return match, nil
}

func (s *matchService) Update(ctx context.Context, id uint, req *models.UpdateMatchRequest) (*entities.Match, error) {
	match, err := s.matchRepo.FindByID(ctx, id)
	if err != nil {
		return nil, errors.New("match not found")
	}

	if match.Status == entities.MatchStatusCompleted {
		return nil, errors.New("cannot update a completed match schedule")
	}

	if req.MatchDate != "" || req.MatchTime != "" {
		dateStr := match.MatchDate.UTC().Format("2006-01-02")
		timeStr := match.MatchDate.UTC().Format("15:04")
		if req.MatchDate != "" {
			dateStr = req.MatchDate
		}
		if req.MatchTime != "" {
			timeStr = req.MatchTime
		}
		matchDatetime, err := time.Parse("2006-01-02 15:04", dateStr+" "+timeStr)
		if err != nil {
			return nil, errors.New("invalid match_date or match_time format. Use YYYY-MM-DD and HH:MM")
		}
		match.MatchDate = matchDatetime
	}

	if req.HomeTeamID != 0 {
		if _, err := s.teamRepo.FindByID(ctx, req.HomeTeamID); err != nil {
			return nil, errors.New("home team not found")
		}
		match.HomeTeamID = req.HomeTeamID
	}

	if req.AwayTeamID != 0 {
		if _, err := s.teamRepo.FindByID(ctx, req.AwayTeamID); err != nil {
			return nil, errors.New("away team not found")
		}
		match.AwayTeamID = req.AwayTeamID
	}

	if match.HomeTeamID == match.AwayTeamID {
		return nil, errors.New("home team and away team must be different")
	}

	if err := s.matchRepo.Update(ctx, match); err != nil {
		return nil, fmt.Errorf("failed to update match: %w", err)
	}

	return s.matchRepo.FindByID(ctx, match.ID)
}

func (s *matchService) Delete(ctx context.Context, id uint) error {
	if _, err := s.matchRepo.FindByID(ctx, id); err != nil {
		return errors.New("match not found")
	}
	return s.matchRepo.Delete(ctx, id)
}

func (s *matchService) buildGoalResponses(ctx context.Context, matchID uint) ([]models.GoalResponse, error) {
	goals, err := s.goalRepo.FindByMatchID(ctx, matchID)
	if err != nil {
		return nil, fmt.Errorf("failed to fetch goals: %w", err)
	}
	responses := make([]models.GoalResponse, 0, len(goals))
	for _, g := range goals {
		responses = append(responses, models.GoalResponse{
			PlayerID:   g.PlayerID,
			PlayerName: g.Player.Name,
			TeamName:   g.Player.Team.Name,
			Minute:     g.Minute,
		})
	}
	return responses, nil
}

func (s *matchService) ReportResult(ctx context.Context, matchID uint, req *models.MatchResultRequest) (*models.MatchResultResponse, error) {
	match, err := s.matchRepo.FindByID(ctx, matchID)
	if err != nil {
		return nil, errors.New("match not found")
	}

	// Validate all goal scorers belong to home or away team, and count per team
	homeGoalCount := 0
	awayGoalCount := 0
	for _, g := range req.Goals {
		player, err := s.playerRepo.FindByID(ctx, g.PlayerID)
		if err != nil {
			return nil, fmt.Errorf("player ID %d not found", g.PlayerID)
		}
		if player.TeamID != match.HomeTeamID && player.TeamID != match.AwayTeamID {
			return nil, fmt.Errorf("player %s (ID %d) does not belong to either team in this match", player.Name, player.ID)
		}
		if player.TeamID == match.HomeTeamID {
			homeGoalCount++
		} else {
			awayGoalCount++
		}
	}

	// Validate score consistency with goals list
	if req.HomeScore != homeGoalCount {
		return nil, fmt.Errorf("home_score (%d) does not match number of goals by home team players (%d)", req.HomeScore, homeGoalCount)
	}
	if req.AwayScore != awayGoalCount {
		return nil, fmt.Errorf("away_score (%d) does not match number of goals by away team players (%d)", req.AwayScore, awayGoalCount)
	}

	// Soft-delete existing goals for this match (allow re-reporting/corrections)
	if err := s.goalRepo.SoftDeleteByMatchID(ctx, matchID); err != nil {
		return nil, fmt.Errorf("failed to clear previous goals: %w", err)
	}

	// Create new goals
	goals := make([]*entities.Goal, 0, len(req.Goals))
	for _, g := range req.Goals {
		goals = append(goals, &entities.Goal{
			MatchID:  matchID,
			PlayerID: g.PlayerID,
			Minute:   g.Minute,
		})
	}

	if err := s.goalRepo.CreateBatch(ctx, goals); err != nil {
		return nil, fmt.Errorf("failed to save goals: %w", err)
	}

	// Upsert match result
	existing, err := s.matchRepo.GetResultByMatchID(ctx, matchID)
	if err != nil {
		// Create new result
		result := &entities.MatchResult{
			MatchID:   matchID,
			HomeScore: req.HomeScore,
			AwayScore: req.AwayScore,
		}
		if err := s.matchRepo.CreateResult(ctx, result); err != nil {
			return nil, fmt.Errorf("failed to create match result: %w", err)
		}
		existing = result
	} else {
		// Update existing
		existing.HomeScore = req.HomeScore
		existing.AwayScore = req.AwayScore
		if err := s.matchRepo.UpdateResult(ctx, existing); err != nil {
			return nil, fmt.Errorf("failed to update match result: %w", err)
		}
	}

	// Mark match as completed
	match.Status = entities.MatchStatusCompleted
	if err := s.matchRepo.Update(ctx, match); err != nil {
		return nil, fmt.Errorf("failed to update match status: %w", err)
	}

	goalResponses, err := s.buildGoalResponses(ctx, matchID)
	if err != nil {
		return nil, err
	}

	return &models.MatchResultResponse{
		MatchID:     matchID,
		HomeScore:   existing.HomeScore,
		AwayScore:   existing.AwayScore,
		FinalStatus: existing.FinalStatus(),
		Goals:       goalResponses,
		CreatedAt:   existing.CreatedAt,
		UpdatedAt:   existing.UpdatedAt,
	}, nil
}

func (s *matchService) GetResult(ctx context.Context, matchID uint) (*models.MatchResultResponse, error) {
	if _, err := s.matchRepo.FindByID(ctx, matchID); err != nil {
		return nil, errors.New("match not found")
	}

	result, err := s.matchRepo.GetResultByMatchID(ctx, matchID)
	if err != nil {
		return nil, errors.New("match result not found, result has not been reported yet")
	}

	goalResponses, err := s.buildGoalResponses(ctx, matchID)
	if err != nil {
		return nil, err
	}

	return &models.MatchResultResponse{
		MatchID:     matchID,
		HomeScore:   result.HomeScore,
		AwayScore:   result.AwayScore,
		FinalStatus: result.FinalStatus(),
		Goals:       goalResponses,
		CreatedAt:   result.CreatedAt,
		UpdatedAt:   result.UpdatedAt,
	}, nil
}
