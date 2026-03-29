package repositories

import (
	"context"
	"fmt"
	"time"

	"test-ayo/internal/domain/entities"
	domainrepo "test-ayo/internal/domain/repositories"

	"gorm.io/gorm"
)

type matchRepository struct {
	db *gorm.DB
}

func NewMatchRepository(db *gorm.DB) domainrepo.MatchRepository {
	return &matchRepository{db: db}
}

func (r *matchRepository) Create(ctx context.Context, match *entities.Match) error {
	return r.db.WithContext(ctx).Create(match).Error
}

func (r *matchRepository) FindAll(ctx context.Context, offset, limit int, status, search string) ([]*entities.Match, int64, error) {
	var matches []*entities.Match
	var total int64

	q := r.db.WithContext(ctx).Model(&entities.Match{})
	if status != "" {
		q = q.Where("matches.status = ?", status)
	}
	if search != "" {
		teamSubQ := r.db.WithContext(ctx).Model(&entities.Team{}).Where("name ILIKE ?", "%"+search+"%").Select("id")
		q = q.Where("home_team_id IN (?) OR away_team_id IN (?)", teamSubQ, teamSubQ)
	}

	if err := q.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	err := q.Preload("HomeTeam").Preload("AwayTeam").
		Order("match_date DESC").
		Offset(offset).Limit(limit).
		Find(&matches).Error
	return matches, total, err
}

func (r *matchRepository) FindByID(ctx context.Context, id uint) (*entities.Match, error) {
	var match entities.Match
	err := r.db.WithContext(ctx).
		Preload("HomeTeam").
		Preload("AwayTeam").
		First(&match, id).Error
	return &match, err
}

func (r *matchRepository) FindCompletedWithResults(ctx context.Context, offset, limit int) ([]*entities.Match, int64, error) {
	var matches []*entities.Match
	var total int64

	q := r.db.WithContext(ctx).Model(&entities.Match{}).Where("status = ?", entities.MatchStatusCompleted)
	if err := q.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	err := q.Preload("HomeTeam").Preload("AwayTeam").
		Order("match_date DESC").
		Offset(offset).Limit(limit).
		Find(&matches).Error
	return matches, total, err
}

func (r *matchRepository) Update(ctx context.Context, match *entities.Match) error {
	return r.db.WithContext(ctx).Save(match).Error
}

func (r *matchRepository) Delete(ctx context.Context, id uint) error {
	return r.db.WithContext(ctx).Delete(&entities.Match{}, id).Error
}

func (r *matchRepository) CreateResult(ctx context.Context, result *entities.MatchResult) error {
	return r.db.WithContext(ctx).Create(result).Error
}

func (r *matchRepository) GetResultByMatchID(ctx context.Context, matchID uint) (*entities.MatchResult, error) {
	var result entities.MatchResult
	err := r.db.WithContext(ctx).Where("match_id = ?", matchID).First(&result).Error
	return &result, err
}

func (r *matchRepository) UpdateResult(ctx context.Context, result *entities.MatchResult) error {
	return r.db.WithContext(ctx).Save(result).Error
}

// SaveResultWithGoals atomically soft-deletes previous goals, inserts new ones,
// upserts the match result, and marks the match as completed — all in one transaction.
func (r *matchRepository) SaveResultWithGoals(ctx context.Context, matchID uint, homeScore, awayScore int, goals []*entities.Goal) error {
	return r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		// 1. Soft-delete existing goals for this match
		if err := tx.Where("match_id = ?", matchID).Delete(&entities.Goal{}).Error; err != nil {
			return fmt.Errorf("clearing previous goals: %w", err)
		}

		// 2. Insert new goals
		if len(goals) > 0 {
			if err := tx.Create(&goals).Error; err != nil {
				return fmt.Errorf("saving goals: %w", err)
			}
		}

		// 3. Upsert match result
		var existing entities.MatchResult
		if err := tx.Where("match_id = ?", matchID).First(&existing).Error; err != nil {
			// No existing result — create
			result := &entities.MatchResult{MatchID: matchID, HomeScore: homeScore, AwayScore: awayScore}
			if err := tx.Create(result).Error; err != nil {
				return fmt.Errorf("creating match result: %w", err)
			}
		} else {
			existing.HomeScore = homeScore
			existing.AwayScore = awayScore
			if err := tx.Save(&existing).Error; err != nil {
				return fmt.Errorf("updating match result: %w", err)
			}
		}

		// 4. Mark match as completed
		if err := tx.Model(&entities.Match{}).Where("id = ?", matchID).
			Update("status", entities.MatchStatusCompleted).Error; err != nil {
			return fmt.Errorf("updating match status: %w", err)
		}

		return nil
	})
}

// CountTeamWins counts total wins for a team (as home or away) up to the given date.
func (r *matchRepository) CountTeamWins(ctx context.Context, teamID uint, upToDate time.Time) (int64, error) {
	var count int64
	err := r.db.WithContext(ctx).
		Model(&entities.Match{}).
		Joins("JOIN match_results ON match_results.match_id = matches.id").
		Where("matches.deleted_at IS NULL").
		Where("matches.status = ?", entities.MatchStatusCompleted).
		Where("matches.match_date <= ?", upToDate).
		Where(
			"(matches.home_team_id = ? AND match_results.home_score > match_results.away_score) OR "+
				"(matches.away_team_id = ? AND match_results.away_score > match_results.home_score)",
			teamID, teamID,
		).
		Count(&count).Error
	return count, err
}
