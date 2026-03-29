package repositories

import (
	"context"

	"test-ayo/internal/domain/entities"
)

type GoalRepository interface {
	CreateBatch(ctx context.Context, goals []*entities.Goal) error
	FindByMatchID(ctx context.Context, matchID uint) ([]*entities.Goal, error)
	GetTopScorersByMatch(ctx context.Context, matchID uint) ([]entities.GoalStats, error)
	SoftDeleteByMatchID(ctx context.Context, matchID uint) error
}
