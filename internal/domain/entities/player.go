package entities

import (
	"time"

	"gorm.io/gorm"
)

// Player positions
const (
	PositionStriker    = "penyerang"
	PositionMidfielder = "gelandang"
	PositionDefender   = "bertahan"
	PositionGoalkeeper = "penjaga gawang"
)

var ValidPositions = map[string]bool{
	PositionStriker:    true,
	PositionMidfielder: true,
	PositionDefender:   true,
	PositionGoalkeeper: true,
}

type Player struct {
	ID           uint           `gorm:"primaryKey" json:"id"`
	TeamID       uint           `gorm:"not null;index" json:"team_id"`
	Team         Team           `gorm:"foreignKey:TeamID" json:"team,omitempty"`
	Name         string         `gorm:"not null" json:"name"`
	Height       float64        `json:"height"` // in cm
	Weight       float64        `json:"weight"` // in kg
	Position     string         `gorm:"not null" json:"position"`
	JerseyNumber int            `gorm:"not null" json:"jersey_number"`
	CreatedAt    time.Time      `json:"created_at"`
	UpdatedAt    time.Time      `json:"updated_at"`
	DeletedAt    gorm.DeletedAt `gorm:"index" json:"-"`
}
