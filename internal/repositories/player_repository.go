package repositories

import (
	"context"

	"test-ayo/internal/domain/entities"
	domainrepo "test-ayo/internal/domain/repositories"

	"gorm.io/gorm"
)

type playerRepository struct {
	db *gorm.DB
}

func NewPlayerRepository(db *gorm.DB) domainrepo.PlayerRepository {
	return &playerRepository{db: db}
}

func (r *playerRepository) Create(ctx context.Context, player *entities.Player) error {
	return r.db.WithContext(ctx).Create(player).Error
}

func (r *playerRepository) FindByTeamID(ctx context.Context, teamID uint, offset, limit int, search, position string) ([]*entities.Player, int64, error) {
	var players []*entities.Player
	var total int64

	q := r.db.WithContext(ctx).Model(&entities.Player{}).Where("team_id = ?", teamID)
	if search != "" {
		q = q.Where("name ILIKE ?", "%"+search+"%")
	}
	if position != "" {
		q = q.Where("position = ?", position)
	}

	if err := q.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	err := q.Preload("Team").Offset(offset).Limit(limit).Find(&players).Error
	return players, total, err
}

func (r *playerRepository) FindByID(ctx context.Context, id uint) (*entities.Player, error) {
	var player entities.Player
	err := r.db.WithContext(ctx).Preload("Team").First(&player, id).Error
	return &player, err
}

func (r *playerRepository) FindByTeamAndJersey(ctx context.Context, teamID uint, jerseyNumber int, excludeID uint) (*entities.Player, error) {
	var player entities.Player
	query := r.db.WithContext(ctx).
		Where("team_id = ? AND jersey_number = ?", teamID, jerseyNumber)

	if excludeID > 0 {
		query = query.Where("id <> ?", excludeID)
	}

	err := query.First(&player).Error
	return &player, err
}

func (r *playerRepository) Update(ctx context.Context, player *entities.Player) error {
	return r.db.WithContext(ctx).Save(player).Error
}

func (r *playerRepository) Delete(ctx context.Context, id uint) error {
	return r.db.WithContext(ctx).Delete(&entities.Player{}, id).Error
}
