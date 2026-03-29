package repositories

import (
	"context"

	"test-ayo/internal/domain/entities"
	domainrepo "test-ayo/internal/domain/repositories"

	"gorm.io/gorm"
)

type teamRepository struct {
	db *gorm.DB
}

func NewTeamRepository(db *gorm.DB) domainrepo.TeamRepository {
	return &teamRepository{db: db}
}

func (r *teamRepository) Create(ctx context.Context, team *entities.Team) error {
	return r.db.WithContext(ctx).Create(team).Error
}

func (r *teamRepository) FindAll(ctx context.Context, offset, limit int, search string) ([]*entities.Team, int64, error) {
	var teams []*entities.Team
	var total int64

	q := r.db.WithContext(ctx).Model(&entities.Team{})
	if search != "" {
		q = q.Where("name ILIKE ? OR city ILIKE ?", "%"+search+"%", "%"+search+"%")
	}

	if err := q.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	err := q.Offset(offset).Limit(limit).Find(&teams).Error
	return teams, total, err
}

func (r *teamRepository) FindByID(ctx context.Context, id uint) (*entities.Team, error) {
	var team entities.Team
	err := r.db.WithContext(ctx).First(&team, id).Error
	return &team, err
}

func (r *teamRepository) FindByName(ctx context.Context, name string) (*entities.Team, error) {
	var team entities.Team
	err := r.db.WithContext(ctx).Where("name = ?", name).First(&team).Error
	return &team, err
}

func (r *teamRepository) Update(ctx context.Context, team *entities.Team) error {
	return r.db.WithContext(ctx).Save(team).Error
}

func (r *teamRepository) Delete(ctx context.Context, id uint) error {
	return r.db.WithContext(ctx).Delete(&entities.Team{}, id).Error
}
