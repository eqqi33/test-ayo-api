package mocks

import (
	"context"

	"test-ayo/internal/domain/entities"
	"test-ayo/internal/models"

	"github.com/stretchr/testify/mock"
)

// ─── AuthService Mock ─────────────────────────────────────────────────────────

type MockAuthService struct {
	mock.Mock
}

func (m *MockAuthService) Register(ctx context.Context, name, email, password string) (*entities.User, error) {
	args := m.Called(ctx, name, email, password)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*entities.User), args.Error(1)
}

func (m *MockAuthService) Login(ctx context.Context, email, password string) (string, *entities.User, error) {
	args := m.Called(ctx, email, password)
	token, _ := args.Get(0).(string)
	if args.Get(1) == nil {
		return token, nil, args.Error(2)
	}
	return token, args.Get(1).(*entities.User), args.Error(2)
}

func (m *MockAuthService) ValidateToken(ctx context.Context, tokenString string) (*entities.User, uint, error) {
	args := m.Called(ctx, tokenString)
	if args.Get(0) == nil {
		return nil, 0, args.Error(2)
	}
	return args.Get(0).(*entities.User), args.Get(1).(uint), args.Error(2)
}

func (m *MockAuthService) Logout(ctx context.Context, sessionID uint) error {
	args := m.Called(ctx, sessionID)
	return args.Error(0)
}

// ─── TeamService Mock ─────────────────────────────────────────────────────────

type MockTeamService struct {
	mock.Mock
}

func (m *MockTeamService) Create(ctx context.Context, req *models.CreateTeamRequest) (*entities.Team, error) {
	args := m.Called(ctx, req)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*entities.Team), args.Error(1)
}

func (m *MockTeamService) GetAll(ctx context.Context, offset, limit int, search string) ([]*entities.Team, int64, error) {
	args := m.Called(ctx, offset, limit, search)
	if args.Get(0) == nil {
		return nil, args.Get(1).(int64), args.Error(2)
	}
	return args.Get(0).([]*entities.Team), args.Get(1).(int64), args.Error(2)
}

func (m *MockTeamService) GetByID(ctx context.Context, id uint) (*entities.Team, error) {
	args := m.Called(ctx, id)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*entities.Team), args.Error(1)
}

func (m *MockTeamService) Update(ctx context.Context, id uint, req *models.UpdateTeamRequest) (*entities.Team, error) {
	args := m.Called(ctx, id, req)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*entities.Team), args.Error(1)
}

func (m *MockTeamService) Delete(ctx context.Context, id uint) error {
	args := m.Called(ctx, id)
	return args.Error(0)
}

// ─── PlayerService Mock ───────────────────────────────────────────────────────

type MockPlayerService struct {
	mock.Mock
}

func (m *MockPlayerService) Create(ctx context.Context, teamID uint, req *models.CreatePlayerRequest) (*entities.Player, error) {
	args := m.Called(ctx, teamID, req)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*entities.Player), args.Error(1)
}

func (m *MockPlayerService) GetByTeam(ctx context.Context, teamID uint, offset, limit int, search, position string) ([]*entities.Player, int64, error) {
	args := m.Called(ctx, teamID, offset, limit, search, position)
	if args.Get(0) == nil {
		return nil, args.Get(1).(int64), args.Error(2)
	}
	return args.Get(0).([]*entities.Player), args.Get(1).(int64), args.Error(2)
}

func (m *MockPlayerService) GetByID(ctx context.Context, id uint) (*entities.Player, error) {
	args := m.Called(ctx, id)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*entities.Player), args.Error(1)
}

func (m *MockPlayerService) Update(ctx context.Context, id uint, req *models.UpdatePlayerRequest) (*entities.Player, error) {
	args := m.Called(ctx, id, req)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*entities.Player), args.Error(1)
}

func (m *MockPlayerService) Delete(ctx context.Context, id uint) error {
	args := m.Called(ctx, id)
	return args.Error(0)
}

// ─── MatchService Mock ────────────────────────────────────────────────────────

type MockMatchService struct {
	mock.Mock
}

func (m *MockMatchService) Create(ctx context.Context, req *models.CreateMatchRequest) (*entities.Match, error) {
	args := m.Called(ctx, req)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*entities.Match), args.Error(1)
}

func (m *MockMatchService) GetAll(ctx context.Context, offset, limit int, status, search string) ([]*entities.Match, int64, error) {
	args := m.Called(ctx, offset, limit, status, search)
	if args.Get(0) == nil {
		return nil, args.Get(1).(int64), args.Error(2)
	}
	return args.Get(0).([]*entities.Match), args.Get(1).(int64), args.Error(2)
}

func (m *MockMatchService) GetByID(ctx context.Context, id uint) (*entities.Match, error) {
	args := m.Called(ctx, id)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*entities.Match), args.Error(1)
}

func (m *MockMatchService) Update(ctx context.Context, id uint, req *models.UpdateMatchRequest) (*entities.Match, error) {
	args := m.Called(ctx, id, req)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*entities.Match), args.Error(1)
}

func (m *MockMatchService) Delete(ctx context.Context, id uint) error {
	args := m.Called(ctx, id)
	return args.Error(0)
}

func (m *MockMatchService) ReportResult(ctx context.Context, matchID uint, req *models.MatchResultRequest) (*models.MatchResultResponse, error) {
	args := m.Called(ctx, matchID, req)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*models.MatchResultResponse), args.Error(1)
}

func (m *MockMatchService) GetResult(ctx context.Context, matchID uint) (*models.MatchResultResponse, error) {
	args := m.Called(ctx, matchID)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*models.MatchResultResponse), args.Error(1)
}

// ─── ReportService Mock ───────────────────────────────────────────────────────

type MockReportService struct {
	mock.Mock
}

func (m *MockReportService) GetMatchReports(ctx context.Context, offset, limit int) ([]*models.MatchReportResponse, int64, error) {
	args := m.Called(ctx, offset, limit)
	if args.Get(0) == nil {
		return nil, args.Get(1).(int64), args.Error(2)
	}
	return args.Get(0).([]*models.MatchReportResponse), args.Get(1).(int64), args.Error(2)
}

func (m *MockReportService) GetMatchReport(ctx context.Context, matchID uint) (*models.MatchReportResponse, error) {
	args := m.Called(ctx, matchID)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*models.MatchReportResponse), args.Error(1)
}
