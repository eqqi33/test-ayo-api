package entities

import (
	"time"

	"gorm.io/gorm"
)

// Match statuses
const (
	MatchStatusScheduled = "scheduled"
	MatchStatusCompleted = "completed"
)

// Match result statuses
const (
	ResultHomeWin = "Tim Home Menang"
	ResultAwayWin = "Tim Away Menang"
	ResultDraw    = "Draw"
)

type Match struct {
	ID         uint           `gorm:"primaryKey" json:"id"`
	MatchDate  time.Time      `gorm:"not null" json:"match_date"`
	HomeTeamID uint           `gorm:"not null" json:"home_team_id"`
	HomeTeam   Team           `gorm:"foreignKey:HomeTeamID" json:"home_team,omitempty"`
	AwayTeamID uint           `gorm:"not null" json:"away_team_id"`
	AwayTeam   Team           `gorm:"foreignKey:AwayTeamID" json:"away_team,omitempty"`
	Status     string         `gorm:"default:'scheduled'" json:"status"`
	CreatedAt  time.Time      `json:"created_at"`
	UpdatedAt  time.Time      `json:"updated_at"`
	DeletedAt  gorm.DeletedAt `gorm:"index" json:"-"`
}

type MatchResult struct {
	ID        uint      `gorm:"primaryKey" json:"id"`
	MatchID   uint      `gorm:"uniqueIndex;not null" json:"match_id"`
	HomeScore int       `gorm:"default:0" json:"home_score"`
	AwayScore int       `gorm:"default:0" json:"away_score"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

func (r *MatchResult) FinalStatus() string {
	switch {
	case r.HomeScore > r.AwayScore:
		return ResultHomeWin
	case r.AwayScore > r.HomeScore:
		return ResultAwayWin
	default:
		return ResultDraw
	}
}
