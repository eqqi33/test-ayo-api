package models

import (
	"time"

	"test-ayo/internal/domain/entities"
)

// ─── Generic Response ─────────────────────────────────────────────────────────

type Response struct {
	Status  string      `json:"status"`
	Message string      `json:"message"`
	Data    interface{} `json:"data,omitempty"`
}

func Success(message string, data interface{}) Response {
	return Response{Status: "success", Message: message, Data: data}
}

func Error(message string) Response {
	return Response{Status: "error", Message: message}
}

// ─── Paginated Response ───────────────────────────────────────────────────────

// PaginationMeta holds pagination metadata.
type PaginationMeta struct {
	Page       int   `json:"page"`
	Limit      int   `json:"limit"`
	Total      int64 `json:"total"`
	TotalPages int   `json:"total_pages"`
	HasNext    bool  `json:"has_next"`
	HasPrev    bool  `json:"has_prev"`
}

// NewPaginationMeta constructs a PaginationMeta.
func NewPaginationMeta(page, limit int, total int64) PaginationMeta {
	totalPgs := 0
	if limit > 0 {
		totalPgs = int((total + int64(limit) - 1) / int64(limit))
	}
	return PaginationMeta{
		Page:       page,
		Limit:      limit,
		Total:      total,
		TotalPages: totalPgs,
		HasNext:    page < totalPgs,
		HasPrev:    page > 1,
	}
}

// PaginatedData wraps a list result with pagination metadata.
type PaginatedData struct {
	Items interface{}    `json:"items"`
	Meta  PaginationMeta `json:"meta"`
}

// SuccessPaginated builds a paginated success response.
func SuccessPaginated(message string, items interface{}, meta PaginationMeta) Response {
	return Response{
		Status:  "success",
		Message: message,
		Data: PaginatedData{
			Items: items,
			Meta:  meta,
		},
	}
}

// ─── Auth Responses ───────────────────────────────────────────────────────────

type AuthResponse struct {
	Token string      `json:"token"`
	User  interface{} `json:"user"`
}

// ─── Match Schedule Response ──────────────────────────────────────────────────

type MatchScheduleResponse struct {
	ID         uint           `json:"id"`
	MatchDate  string         `json:"match_date"` // "2025-04-01"
	MatchTime  string         `json:"match_time"` // "19:00"
	HomeTeamID uint           `json:"home_team_id"`
	HomeTeam   *entities.Team `json:"home_team,omitempty"`
	AwayTeamID uint           `json:"away_team_id"`
	AwayTeam   *entities.Team `json:"away_team,omitempty"`
	Status     string         `json:"status"`
	CreatedAt  time.Time      `json:"created_at"`
	UpdatedAt  time.Time      `json:"updated_at"`
}

// ─── Match Result Response ────────────────────────────────────────────────────

type MatchResultResponse struct {
	MatchID     uint           `json:"match_id"`
	HomeScore   int            `json:"home_score"`
	AwayScore   int            `json:"away_score"`
	FinalStatus string         `json:"final_status"`
	Goals       []GoalResponse `json:"goals"`
	CreatedAt   time.Time      `json:"created_at"`
	UpdatedAt   time.Time      `json:"updated_at"`
}

// ─── Report Response ──────────────────────────────────────────────────────────

type GoalResponse struct {
	PlayerID   uint   `json:"player_id"`
	PlayerName string `json:"player_name"`
	TeamName   string `json:"team_name"`
	Minute     int    `json:"minute"`
}

type TopScorerResponse struct {
	PlayerID   uint   `json:"player_id"`
	PlayerName string `json:"player_name"`
	TeamName   string `json:"team_name"`
	GoalCount  int64  `json:"goal_count"`
}

type MatchReportResponse struct {
	MatchID           uint                `json:"match_id"`
	MatchDate         string              `json:"match_date"` // "2025-04-01"
	MatchTime         string              `json:"match_time"` // "19:00"
	HomeTeam          string              `json:"home_team"`
	AwayTeam          string              `json:"away_team"`
	HomeScore         int                 `json:"home_score"`
	AwayScore         int                 `json:"away_score"`
	MatchStatus       string              `json:"match_status"`
	TopScorers        []TopScorerResponse `json:"top_scorers"`
	HomeTeamTotalWins int64               `json:"home_team_total_wins"`
	AwayTeamTotalWins int64               `json:"away_team_total_wins"`
	Goals             []GoalResponse      `json:"goals"`
}
