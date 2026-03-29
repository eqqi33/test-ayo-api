package entities

import (
	"time"

	"gorm.io/gorm"
)

type Goal struct {
	ID        uint           `gorm:"primaryKey" json:"id"`
	MatchID   uint           `gorm:"not null;index" json:"match_id"`
	PlayerID  uint           `gorm:"not null;index" json:"player_id"`
	Player    Player         `gorm:"foreignKey:PlayerID" json:"player,omitempty"`
	Minute    int            `gorm:"not null" json:"minute"`
	CreatedAt time.Time      `json:"created_at"`
	UpdatedAt time.Time      `json:"updated_at"`
	DeletedAt gorm.DeletedAt `gorm:"index" json:"-"`
}

// GoalStats holds aggregated goal stats per player in a match
type GoalStats struct {
	PlayerID   uint
	PlayerName string
	TeamName   string
	GoalCount  int64
}
