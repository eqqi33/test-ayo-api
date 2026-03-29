package repositories

import (
	"context"

	"test-ayo/internal/domain/entities"
)

type UserRepository interface {
	Create(ctx context.Context, user *entities.User) error
	FindByID(ctx context.Context, id uint) (*entities.User, error)
	FindByEmail(ctx context.Context, email string) (*entities.User, error)
}

type UserSessionRepository interface {
	Create(ctx context.Context, session *entities.UserSession) error
	FindByID(ctx context.Context, id uint) (*entities.UserSession, error)
	Delete(ctx context.Context, id uint) error
}
