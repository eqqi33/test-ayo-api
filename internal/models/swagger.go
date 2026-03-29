package models

// File ini berisi tipe-tipe konkret yang digunakan khusus untuk dokumentasi Swagger.
// Swaggo tidak bisa mengurai gin.H atau interface{} secara otomatis,
// sehingga diperlukan tipe eksplisit dengan contoh nilai.

// ─── Generic ─────────────────────────────────────────────────────────────────

// ErrorResponse is the standard error body
type ErrorResponse struct {
	Status  string `json:"status" example:"error"`
	Message string `json:"message" example:"deskripsi kesalahan"`
}

// ─── Auth ─────────────────────────────────────────────────────────────────────

// SwaggerUserData represents the user object returned in auth responses
type SwaggerUserData struct {
	ID    uint   `json:"id" example:"1"`
	Name  string `json:"name" example:"Admin XYZ"`
	Email string `json:"email" example:"admin@xyz.com"`
}

// SwaggerRegisterResponse is the response for successful registration
type SwaggerRegisterResponse struct {
	Status  string          `json:"status" example:"success"`
	Message string          `json:"message" example:"admin registered successfully"`
	Data    SwaggerUserData `json:"data"`
}

// SwaggerLoginData is the data object in login response
type SwaggerLoginData struct {
	Token string          `json:"token" example:"eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9..."`
	User  SwaggerUserData `json:"user"`
}

// SwaggerLoginResponse is the response for successful login
type SwaggerLoginResponse struct {
	Status  string           `json:"status" example:"success"`
	Message string           `json:"message" example:"login successful"`
	Data    SwaggerLoginData `json:"data"`
}

// SwaggerLogoutResponse is the response for successful logout
type SwaggerLogoutResponse struct {
	Status  string `json:"status" example:"success"`
	Message string `json:"message" example:"logout successful"`
}

// ─── Team ─────────────────────────────────────────────────────────────────────

// SwaggerTeamData represents a team object in responses
type SwaggerTeamData struct {
	ID          uint   `json:"id" example:"1"`
	Name        string `json:"name" example:"Garuda FC"`
	Logo        string `json:"logo" example:"https://example.com/logo.png"`
	YearFounded int    `json:"year_founded" example:"2010"`
	Address     string `json:"address" example:"Jl. Merdeka No. 1"`
	City        string `json:"city" example:"Jakarta"`
	CreatedAt   string `json:"created_at" example:"2025-04-01T10:00:00Z"`
	UpdatedAt   string `json:"updated_at" example:"2025-04-01T10:00:00Z"`
}

// SwaggerTeamResponse is the response for a single team
type SwaggerTeamResponse struct {
	Status  string          `json:"status" example:"success"`
	Message string          `json:"message" example:"team created successfully"`
	Data    SwaggerTeamData `json:"data"`
}

// SwaggerTeamListResponse is the response for a list of teams
type SwaggerTeamListResponse struct {
	Status  string            `json:"status" example:"success"`
	Message string            `json:"message" example:"teams retrieved successfully"`
	Data    []SwaggerTeamData `json:"data"`
}

// ─── Player ───────────────────────────────────────────────────────────────────

// SwaggerTeamRef is a minimal team reference embedded in player responses
type SwaggerTeamRef struct {
	ID   uint   `json:"id" example:"1"`
	Name string `json:"name" example:"Garuda FC"`
}

// SwaggerPlayerData represents a player object in responses
type SwaggerPlayerData struct {
	ID           uint           `json:"id" example:"1"`
	TeamID       uint           `json:"team_id" example:"1"`
	Team         SwaggerTeamRef `json:"team"`
	Name         string         `json:"name" example:"Budi Santoso"`
	Height       float64        `json:"height" example:"175.5"`
	Weight       float64        `json:"weight" example:"68.0"`
	Position     string         `json:"position" example:"penyerang"`
	JerseyNumber int            `json:"jersey_number" example:"9"`
	CreatedAt    string         `json:"created_at" example:"2025-04-01T10:00:00Z"`
	UpdatedAt    string         `json:"updated_at" example:"2025-04-01T10:00:00Z"`
}

// SwaggerPlayerResponse is the response for a single player
type SwaggerPlayerResponse struct {
	Status  string            `json:"status" example:"success"`
	Message string            `json:"message" example:"player created successfully"`
	Data    SwaggerPlayerData `json:"data"`
}

// SwaggerPlayerListResponse is the response for a list of players
type SwaggerPlayerListResponse struct {
	Status  string              `json:"status" example:"success"`
	Message string              `json:"message" example:"players retrieved successfully"`
	Data    []SwaggerPlayerData `json:"data"`
}

// ─── Match Schedule ───────────────────────────────────────────────────────────

// SwaggerMatchData represents a match schedule object in responses
type SwaggerMatchData struct {
	ID         uint           `json:"id" example:"1"`
	MatchDate  string         `json:"match_date" example:"2025-04-15"`
	MatchTime  string         `json:"match_time" example:"19:00"`
	HomeTeamID uint           `json:"home_team_id" example:"1"`
	HomeTeam   SwaggerTeamRef `json:"home_team"`
	AwayTeamID uint           `json:"away_team_id" example:"2"`
	AwayTeam   SwaggerTeamRef `json:"away_team"`
	Status     string         `json:"status" example:"scheduled"`
	CreatedAt  string         `json:"created_at" example:"2025-04-01T10:00:00Z"`
	UpdatedAt  string         `json:"updated_at" example:"2025-04-01T10:00:00Z"`
}

// SwaggerMatchResponse is the response for a single match schedule
type SwaggerMatchResponse struct {
	Status  string           `json:"status" example:"success"`
	Message string           `json:"message" example:"match scheduled successfully"`
	Data    SwaggerMatchData `json:"data"`
}

// SwaggerMatchListResponse is the response for a list of matches
type SwaggerMatchListResponse struct {
	Status  string             `json:"status" example:"success"`
	Message string             `json:"message" example:"matches retrieved successfully"`
	Data    []SwaggerMatchData `json:"data"`
}

// ─── Match Result ─────────────────────────────────────────────────────────────

// SwaggerGoalData represents a goal entry in match result responses
type SwaggerGoalData struct {
	PlayerID   uint   `json:"player_id" example:"1"`
	PlayerName string `json:"player_name" example:"Budi Santoso"`
	TeamName   string `json:"team_name" example:"Garuda FC"`
	Minute     int    `json:"minute" example:"23"`
}

// SwaggerMatchResultData represents the data object in match result response
type SwaggerMatchResultData struct {
	MatchID     uint              `json:"match_id" example:"1"`
	HomeScore   int               `json:"home_score" example:"2"`
	AwayScore   int               `json:"away_score" example:"1"`
	FinalStatus string            `json:"final_status" example:"Tim Home Menang"`
	Goals       []SwaggerGoalData `json:"goals"`
	CreatedAt   string            `json:"created_at" example:"2025-04-15T21:00:00Z"`
	UpdatedAt   string            `json:"updated_at" example:"2025-04-15T21:00:00Z"`
}

// SwaggerMatchResultResponse is the response for match result
type SwaggerMatchResultResponse struct {
	Status  string                 `json:"status" example:"success"`
	Message string                 `json:"message" example:"match result reported successfully"`
	Data    SwaggerMatchResultData `json:"data"`
}

// ─── Report ───────────────────────────────────────────────────────────────────

// SwaggerTopScorerData represents a top scorer entry in report responses
type SwaggerTopScorerData struct {
	PlayerID   uint   `json:"player_id" example:"1"`
	PlayerName string `json:"player_name" example:"Budi Santoso"`
	TeamName   string `json:"team_name" example:"Garuda FC"`
	GoalCount  int64  `json:"goal_count" example:"2"`
}

// SwaggerMatchReportData represents the data object in match report response
type SwaggerMatchReportData struct {
	MatchID           uint                   `json:"match_id" example:"1"`
	MatchDate         string                 `json:"match_date" example:"2025-04-15"`
	MatchTime         string                 `json:"match_time" example:"19:00"`
	HomeTeam          string                 `json:"home_team" example:"Garuda FC"`
	AwayTeam          string                 `json:"away_team" example:"Nusantara United"`
	HomeScore         int                    `json:"home_score" example:"2"`
	AwayScore         int                    `json:"away_score" example:"1"`
	MatchStatus       string                 `json:"match_status" example:"Tim Home Menang"`
	TopScorers        []SwaggerTopScorerData `json:"top_scorers"`
	HomeTeamTotalWins int64                  `json:"home_team_total_wins" example:"3"`
	AwayTeamTotalWins int64                  `json:"away_team_total_wins" example:"1"`
	Goals             []SwaggerGoalData      `json:"goals"`
}

// SwaggerMatchReportResponse is the response for a single match report
type SwaggerMatchReportResponse struct {
	Status  string                 `json:"status" example:"success"`
	Message string                 `json:"message" example:"match report retrieved successfully"`
	Data    SwaggerMatchReportData `json:"data"`
}

// SwaggerMatchReportListResponse is the response for a list of match reports
type SwaggerMatchReportListResponse struct {
	Status  string                   `json:"status" example:"success"`
	Message string                   `json:"message" example:"match reports retrieved successfully"`
	Data    []SwaggerMatchReportData `json:"data"`
}

// SwaggerDeleteResponse is the response for delete operations
type SwaggerDeleteResponse struct {
	Status  string `json:"status" example:"success"`
	Message string `json:"message" example:"deleted successfully"`
}

// ─── Pagination Meta ──────────────────────────────────────────────────────────

// SwaggerPaginationMeta represents pagination metadata
type SwaggerPaginationMeta struct {
	Page       int   `json:"page" example:"1"`
	Limit      int   `json:"limit" example:"20"`
	Total      int64 `json:"total" example:"100"`
	TotalPages int   `json:"total_pages" example:"5"`
	HasNext    bool  `json:"has_next" example:"true"`
	HasPrev    bool  `json:"has_prev" example:"false"`
}

// SwaggerPaginatedTeamData is the data field in the paginated team list response
type SwaggerPaginatedTeamData struct {
	Items []SwaggerTeamData     `json:"items"`
	Meta  SwaggerPaginationMeta `json:"meta"`
}

// SwaggerPaginatedTeamResponse is the paginated response for a list of teams
type SwaggerPaginatedTeamResponse struct {
	Status  string                   `json:"status" example:"success"`
	Message string                   `json:"message" example:"teams retrieved successfully"`
	Data    SwaggerPaginatedTeamData `json:"data"`
}

// SwaggerPaginatedPlayerData is the data field in the paginated player list response
type SwaggerPaginatedPlayerData struct {
	Items []SwaggerPlayerData   `json:"items"`
	Meta  SwaggerPaginationMeta `json:"meta"`
}

// SwaggerPaginatedPlayerResponse is the paginated response for a list of players
type SwaggerPaginatedPlayerResponse struct {
	Status  string                     `json:"status" example:"success"`
	Message string                     `json:"message" example:"players retrieved successfully"`
	Data    SwaggerPaginatedPlayerData `json:"data"`
}

// SwaggerPaginatedMatchData is the data field in the paginated match list response
type SwaggerPaginatedMatchData struct {
	Items []SwaggerMatchData    `json:"items"`
	Meta  SwaggerPaginationMeta `json:"meta"`
}

// SwaggerPaginatedMatchResponse is the paginated response for a list of matches
type SwaggerPaginatedMatchResponse struct {
	Status  string                    `json:"status" example:"success"`
	Message string                    `json:"message" example:"matches retrieved successfully"`
	Data    SwaggerPaginatedMatchData `json:"data"`
}

// SwaggerPaginatedReportData is the data field in the paginated match report list response
type SwaggerPaginatedReportData struct {
	Items []SwaggerMatchReportData `json:"items"`
	Meta  SwaggerPaginationMeta    `json:"meta"`
}

// SwaggerPaginatedReportResponse is the paginated response for a list of match reports
type SwaggerPaginatedReportResponse struct {
	Status  string                     `json:"status" example:"success"`
	Message string                     `json:"message" example:"match reports retrieved successfully"`
	Data    SwaggerPaginatedReportData `json:"data"`
}
