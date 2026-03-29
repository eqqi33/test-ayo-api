package repositories

import (
	"context"
	"time"

	"test-ayo/internal/domain/entities"
)

type MatchRepository interface {
	Create(ctx context.Context, match *entities.Match) error
	FindAll(ctx context.Context, offset, limit int, status, search string) ([]*entities.Match, int64, error)
	FindByID(ctx context.Context, id uint) (*entities.Match, error)
	FindCompletedWithResults(ctx context.Context, offset, limit int) ([]*entities.Match, int64, error)
	Update(ctx context.Context, match *entities.Match) error
	Delete(ctx context.Context, id uint) error

	// Match result
	CreateResult(ctx context.Context, result *entities.MatchResult) error
	GetResultByMatchID(ctx context.Context, matchID uint) (*entities.MatchResult, error)
	UpdateResult(ctx context.Context, result *entities.MatchResult) error

	// SaveResultWithGoals atomically soft-deletes previous goals, inserts new ones,
	// upserts the match result, and marks the match as completed — all in one transaction.
	SaveResultWithGoals(ctx context.Context, matchID uint, homeScore, awayScore int, goals []*entities.Goal) error

	// Aggregation for reports
	CountTeamWins(ctx context.Context, teamID uint, upToDate time.Time) (int64, error)
}
