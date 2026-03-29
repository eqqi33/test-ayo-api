package models

// ─── Auth Requests ───────────────────────────────────────────────────────────

type RegisterRequest struct {
	Name     string `json:"name" binding:"required,min=2,max=100"`
	Email    string `json:"email" binding:"required,email"`
	Password string `json:"password" binding:"required,min=8"`
}

type LoginRequest struct {
	Email    string `json:"email" binding:"required,email"`
	Password string `json:"password" binding:"required"`
}

// ─── Team Requests ────────────────────────────────────────────────────────────

type CreateTeamRequest struct {
	Name        string `json:"name" binding:"required,min=2,max=100"`
	Logo        string `json:"logo" binding:"omitempty,max=512"`
	YearFounded int    `json:"year_founded" binding:"required,min=1800,max=2100"`
	Address     string `json:"address" binding:"required,min=2,max=200"`
	City        string `json:"city" binding:"required,min=2,max=100"`
}

type UpdateTeamRequest struct {
	Name        string `json:"name" binding:"omitempty,min=2,max=100"`
	Logo        string `json:"logo" binding:"omitempty,max=512"`
	YearFounded int    `json:"year_founded" binding:"omitempty,min=1800,max=2100"`
	Address     string `json:"address" binding:"omitempty,min=2,max=200"`
	City        string `json:"city" binding:"omitempty,min=2,max=100"`
}

// ─── Player Requests ──────────────────────────────────────────────────────────

type CreatePlayerRequest struct {
	Name         string  `json:"name" binding:"required,min=2,max=100"`
	Height       float64 `json:"height" binding:"required,gt=0"`
	Weight       float64 `json:"weight" binding:"required,gt=0"`
	Position     string  `json:"position" binding:"required"`
	JerseyNumber int     `json:"jersey_number" binding:"required,min=1,max=99"`
}

type UpdatePlayerRequest struct {
	Name         string  `json:"name" binding:"omitempty,min=2,max=100"`
	Height       float64 `json:"height" binding:"omitempty,gt=0"`
	Weight       float64 `json:"weight" binding:"omitempty,gt=0"`
	Position     string  `json:"position"`
	JerseyNumber int     `json:"jersey_number" binding:"omitempty,min=1,max=99"`
}

// ─── Match Requests ───────────────────────────────────────────────────────────

type CreateMatchRequest struct {
	MatchDate  string `json:"match_date" binding:"required"` // YYYY-MM-DD e.g. "2025-04-01"
	MatchTime  string `json:"match_time" binding:"required"` // HH:MM e.g. "19:00"
	HomeTeamID uint   `json:"home_team_id" binding:"required"`
	AwayTeamID uint   `json:"away_team_id" binding:"required"`
}

type UpdateMatchRequest struct {
	MatchDate  string `json:"match_date"` // YYYY-MM-DD
	MatchTime  string `json:"match_time"` // HH:MM
	HomeTeamID uint   `json:"home_team_id"`
	AwayTeamID uint   `json:"away_team_id"`
}

// ─── Match Result Requests ────────────────────────────────────────────────────

type GoalRequest struct {
	PlayerID uint `json:"player_id" binding:"required"`
	Minute   int  `json:"minute" binding:"required,min=1,max=120"`
}

type MatchResultRequest struct {
	HomeScore int           `json:"home_score" binding:"min=0"`
	AwayScore int           `json:"away_score" binding:"min=0"`
	Goals     []GoalRequest `json:"goals" binding:"max=50"`
}

// ─── Pagination ───────────────────────────────────────────────────────────────

type PaginationQuery struct {
	Page  int `form:"page"`
	Limit int `form:"limit"`
}

func (p *PaginationQuery) Normalize() {
	if p.Page < 1 {
		p.Page = 1
	}
	if p.Limit < 1 {
		p.Limit = 20
	}
	if p.Limit > 50 {
		p.Limit = 50
	}
}

func (p *PaginationQuery) Offset() int {
	return (p.Page - 1) * p.Limit
}

// TeamListQuery holds query params for listing teams.
type TeamListQuery struct {
	PaginationQuery
	Search string `form:"search" binding:"omitempty,max=100"` // cari berdasarkan nama atau kota
}

// PlayerListQuery holds query params for listing players in a team.
type PlayerListQuery struct {
	PaginationQuery
	Search   string `form:"search" binding:"omitempty,max=100"`  // cari berdasarkan nama
	Position string `form:"position" binding:"omitempty,max=50"` // filter berdasarkan posisi
}

// MatchListQuery holds query params for listing matches.
type MatchListQuery struct {
	PaginationQuery
	Status string `form:"status" binding:"omitempty,max=20"` // scheduled, completed
	Search string `form:"search"`                            // cari berdasarkan nama tim
}

// ReportListQuery holds query params for listing match reports.
type ReportListQuery struct {
	PaginationQuery
}
