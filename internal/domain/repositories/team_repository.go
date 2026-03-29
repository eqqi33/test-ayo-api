package repositories

import (
	"context"

	"test-ayo/internal/domain/entities"
)

type TeamRepository interface {
	Create(ctx context.Context, team *entities.Team) error
	FindAll(ctx context.Context, offset, limit int, search string) ([]*entities.Team, int64, error)
	FindByID(ctx context.Context, id uint) (*entities.Team, error)
	FindByName(ctx context.Context, name string) (*entities.Team, error)
	Update(ctx context.Context, team *entities.Team) error
	Delete(ctx context.Context, id uint) error
}
