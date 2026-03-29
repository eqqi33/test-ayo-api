package services

import (
	"context"
	"fmt"

	domainrepo "test-ayo/internal/domain/repositories"
	"test-ayo/internal/models"
)

type ReportService interface {
	GetMatchReports(ctx context.Context, offset, limit int) ([]*models.MatchReportResponse, int64, error)
	GetMatchReport(ctx context.Context, matchID uint) (*models.MatchReportResponse, error)
}

type reportService struct {
	matchRepo domainrepo.MatchRepository
	goalRepo  domainrepo.GoalRepository
}

func NewReportService(matchRepo domainrepo.MatchRepository, goalRepo domainrepo.GoalRepository) ReportService {
	return &reportService{matchRepo: matchRepo, goalRepo: goalRepo}
}

func (s *reportService) GetMatchReports(ctx context.Context, offset, limit int) ([]*models.MatchReportResponse, int64, error) {
	matches, total, err := s.matchRepo.FindCompletedWithResults(ctx, offset, limit)
	if err != nil {
		return nil, 0, fmt.Errorf("failed to fetch completed matches: %w", err)
	}

	reports := make([]*models.MatchReportResponse, 0, len(matches))
	for _, match := range matches {
		report, err := s.buildReport(ctx, match.ID)
		if err != nil {
			continue // skip matches without results
		}
		reports = append(reports, report)
	}

	return reports, total, nil
}

func (s *reportService) GetMatchReport(ctx context.Context, matchID uint) (*models.MatchReportResponse, error) {
	return s.buildReport(ctx, matchID)
}

func (s *reportService) buildReport(ctx context.Context, matchID uint) (*models.MatchReportResponse, error) {
	match, err := s.matchRepo.FindByID(ctx, matchID)
	if err != nil {
		return nil, fmt.Errorf("match not found")
	}

	result, err := s.matchRepo.GetResultByMatchID(ctx, matchID)
	if err != nil {
		return nil, fmt.Errorf("match result not reported yet")
	}

	// Fetch goals with player info
	goals, err := s.goalRepo.FindByMatchID(ctx, matchID)
	if err != nil {
		return nil, fmt.Errorf("failed to fetch goals: %w", err)
	}

	goalResponses := make([]models.GoalResponse, 0, len(goals))
	for _, g := range goals {
		goalResponses = append(goalResponses, models.GoalResponse{
			PlayerID:   g.PlayerID,
			PlayerName: g.Player.Name,
			TeamName:   g.Player.Team.Name,
			Minute:     g.Minute,
		})
	}

	// Find top scorer(s) in this match
	topScorers, err := s.goalRepo.GetTopScorersByMatch(ctx, matchID)
	if err != nil {
		return nil, fmt.Errorf("failed to fetch top scorers: %w", err)
	}

	topScorerResponses := make([]models.TopScorerResponse, 0)
	if len(topScorers) > 0 {
		maxGoals := topScorers[0].GoalCount
		for _, ts := range topScorers {
			if ts.GoalCount < maxGoals {
				break
			}
			topScorerResponses = append(topScorerResponses, models.TopScorerResponse{
				PlayerID:   ts.PlayerID,
				PlayerName: ts.PlayerName,
				TeamName:   ts.TeamName,
				GoalCount:  ts.GoalCount,
			})
		}
	}

	// Accumulative wins up to and including this match date
	homeWins, err := s.matchRepo.CountTeamWins(ctx, match.HomeTeamID, match.MatchDate)
	if err != nil {
		return nil, fmt.Errorf("failed to count home team wins: %w", err)
	}

	awayWins, err := s.matchRepo.CountTeamWins(ctx, match.AwayTeamID, match.MatchDate)
	if err != nil {
		return nil, fmt.Errorf("failed to count away team wins: %w", err)
	}

	return &models.MatchReportResponse{
		MatchID:           match.ID,
		MatchDate:         match.MatchDate.UTC().Format("2006-01-02"),
		MatchTime:         match.MatchDate.UTC().Format("15:04"),
		HomeTeam:          match.HomeTeam.Name,
		AwayTeam:          match.AwayTeam.Name,
		HomeScore:         result.HomeScore,
		AwayScore:         result.AwayScore,
		MatchStatus:       result.FinalStatus(),
		TopScorers:        topScorerResponses,
		HomeTeamTotalWins: homeWins,
		AwayTeamTotalWins: awayWins,
		Goals:             goalResponses,
	}, nil
}
