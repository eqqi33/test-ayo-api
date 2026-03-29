package repositories

import (
	"context"

	"test-ayo/internal/domain/entities"
)

type PlayerRepository interface {
	Create(ctx context.Context, player *entities.Player) error
	FindByTeamID(ctx context.Context, teamID uint, offset, limit int, search, position string) ([]*entities.Player, int64, error)
	FindByID(ctx context.Context, id uint) (*entities.Player, error)
	FindByTeamAndJersey(ctx context.Context, teamID uint, jerseyNumber int, excludeID uint) (*entities.Player, error)
	Update(ctx context.Context, player *entities.Player) error
	Delete(ctx context.Context, id uint) error
}
