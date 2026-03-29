package repositories

import (
	"context"

	"test-ayo/internal/domain/entities"
	domainrepo "test-ayo/internal/domain/repositories"

	"gorm.io/gorm"
)

type goalRepository struct {
	db *gorm.DB
}

func NewGoalRepository(db *gorm.DB) domainrepo.GoalRepository {
	return &goalRepository{db: db}
}

func (r *goalRepository) CreateBatch(ctx context.Context, goals []*entities.Goal) error {
	if len(goals) == 0 {
		return nil
	}
	return r.db.WithContext(ctx).Create(&goals).Error
}

func (r *goalRepository) FindByMatchID(ctx context.Context, matchID uint) ([]*entities.Goal, error) {
	var goals []*entities.Goal
	err := r.db.WithContext(ctx).
		Preload("Player").
		Preload("Player.Team").
		Where("match_id = ?", matchID).
		Order("minute ASC").
		Find(&goals).Error
	return goals, err
}

func (r *goalRepository) GetTopScorersByMatch(ctx context.Context, matchID uint) ([]entities.GoalStats, error) {
	type rawResult struct {
		PlayerID   uint
		PlayerName string
		TeamName   string
		GoalCount  int64
	}

	var rawResults []rawResult
	err := r.db.WithContext(ctx).
		Model(&entities.Goal{}).
		Select("goals.player_id, players.name as player_name, teams.name as team_name, COUNT(*) as goal_count").
		Joins("JOIN players ON players.id = goals.player_id AND players.deleted_at IS NULL").
		Joins("JOIN teams ON teams.id = players.team_id AND teams.deleted_at IS NULL").
		Where("goals.match_id = ? AND goals.deleted_at IS NULL", matchID).
		Group("goals.player_id, players.name, teams.name").
		Order("goal_count DESC").
		Scan(&rawResults).Error
	if err != nil {
		return nil, err
	}

	stats := make([]entities.GoalStats, len(rawResults))
	for i, r := range rawResults {
		stats[i] = entities.GoalStats{
			PlayerID:   r.PlayerID,
			PlayerName: r.PlayerName,
			TeamName:   r.TeamName,
			GoalCount:  r.GoalCount,
		}
	}
	return stats, nil
}

func (r *goalRepository) SoftDeleteByMatchID(ctx context.Context, matchID uint) error {
	return r.db.WithContext(ctx).
		Where("match_id = ?", matchID).
		Delete(&entities.Goal{}).Error
}
