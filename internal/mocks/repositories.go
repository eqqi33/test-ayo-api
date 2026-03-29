package mocks

import (
	"context"
	"time"

	"test-ayo/internal/domain/entities"

	"github.com/stretchr/testify/mock"
)

// ─── UserRepository Mock ──────────────────────────────────────────────────────

type MockUserRepository struct {
	mock.Mock
}

func (m *MockUserRepository) Create(ctx context.Context, user *entities.User) error {
	args := m.Called(ctx, user)
	return args.Error(0)
}

func (m *MockUserRepository) FindByID(ctx context.Context, id uint) (*entities.User, error) {
	args := m.Called(ctx, id)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*entities.User), args.Error(1)
}

func (m *MockUserRepository) FindByEmail(ctx context.Context, email string) (*entities.User, error) {
	args := m.Called(ctx, email)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*entities.User), args.Error(1)
}

// ─── UserSessionRepository Mock ───────────────────────────────────────────────

type MockUserSessionRepository struct {
	mock.Mock
}

func (m *MockUserSessionRepository) Create(ctx context.Context, session *entities.UserSession) error {
	args := m.Called(ctx, session)
	return args.Error(0)
}

func (m *MockUserSessionRepository) FindByID(ctx context.Context, id uint) (*entities.UserSession, error) {
	args := m.Called(ctx, id)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*entities.UserSession), args.Error(1)
}

func (m *MockUserSessionRepository) Delete(ctx context.Context, id uint) error {
	args := m.Called(ctx, id)
	return args.Error(0)
}

// ─── TeamRepository Mock ──────────────────────────────────────────────────────

type MockTeamRepository struct {
	mock.Mock
}

func (m *MockTeamRepository) Create(ctx context.Context, team *entities.Team) error {
	args := m.Called(ctx, team)
	return args.Error(0)
}

func (m *MockTeamRepository) FindAll(ctx context.Context, offset, limit int, search string) ([]*entities.Team, int64, error) {
	args := m.Called(ctx, offset, limit, search)
	if args.Get(0) == nil {
		return nil, args.Get(1).(int64), args.Error(2)
	}
	return args.Get(0).([]*entities.Team), args.Get(1).(int64), args.Error(2)
}

func (m *MockTeamRepository) FindByID(ctx context.Context, id uint) (*entities.Team, error) {
	args := m.Called(ctx, id)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*entities.Team), args.Error(1)
}

func (m *MockTeamRepository) FindByName(ctx context.Context, name string) (*entities.Team, error) {
	args := m.Called(ctx, name)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*entities.Team), args.Error(1)
}

func (m *MockTeamRepository) Update(ctx context.Context, team *entities.Team) error {
	args := m.Called(ctx, team)
	return args.Error(0)
}

func (m *MockTeamRepository) Delete(ctx context.Context, id uint) error {
	args := m.Called(ctx, id)
	return args.Error(0)
}

// ─── PlayerRepository Mock ────────────────────────────────────────────────────

type MockPlayerRepository struct {
	mock.Mock
}

func (m *MockPlayerRepository) Create(ctx context.Context, player *entities.Player) error {
	args := m.Called(ctx, player)
	return args.Error(0)
}

func (m *MockPlayerRepository) FindByTeamID(ctx context.Context, teamID uint, offset, limit int, search, position string) ([]*entities.Player, int64, error) {
	args := m.Called(ctx, teamID, offset, limit, search, position)
	if args.Get(0) == nil {
		return nil, args.Get(1).(int64), args.Error(2)
	}
	return args.Get(0).([]*entities.Player), args.Get(1).(int64), args.Error(2)
}

func (m *MockPlayerRepository) FindByID(ctx context.Context, id uint) (*entities.Player, error) {
	args := m.Called(ctx, id)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*entities.Player), args.Error(1)
}

func (m *MockPlayerRepository) FindByTeamAndJersey(ctx context.Context, teamID uint, jerseyNumber int, excludeID uint) (*entities.Player, error) {
	args := m.Called(ctx, teamID, jerseyNumber, excludeID)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*entities.Player), args.Error(1)
}

func (m *MockPlayerRepository) Update(ctx context.Context, player *entities.Player) error {
	args := m.Called(ctx, player)
	return args.Error(0)
}

func (m *MockPlayerRepository) Delete(ctx context.Context, id uint) error {
	args := m.Called(ctx, id)
	return args.Error(0)
}

// ─── MatchRepository Mock ─────────────────────────────────────────────────────

type MockMatchRepository struct {
	mock.Mock
}

func (m *MockMatchRepository) Create(ctx context.Context, match *entities.Match) error {
	args := m.Called(ctx, match)
	return args.Error(0)
}

func (m *MockMatchRepository) FindAll(ctx context.Context, offset, limit int, status, search string) ([]*entities.Match, int64, error) {
	args := m.Called(ctx, offset, limit, status, search)
	if args.Get(0) == nil {
		return nil, args.Get(1).(int64), args.Error(2)
	}
	return args.Get(0).([]*entities.Match), args.Get(1).(int64), args.Error(2)
}

func (m *MockMatchRepository) FindByID(ctx context.Context, id uint) (*entities.Match, error) {
	args := m.Called(ctx, id)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*entities.Match), args.Error(1)
}

func (m *MockMatchRepository) FindCompletedWithResults(ctx context.Context, offset, limit int) ([]*entities.Match, int64, error) {
	args := m.Called(ctx, offset, limit)
	if args.Get(0) == nil {
		return nil, args.Get(1).(int64), args.Error(2)
	}
	return args.Get(0).([]*entities.Match), args.Get(1).(int64), args.Error(2)
}

func (m *MockMatchRepository) Update(ctx context.Context, match *entities.Match) error {
	args := m.Called(ctx, match)
	return args.Error(0)
}

func (m *MockMatchRepository) Delete(ctx context.Context, id uint) error {
	args := m.Called(ctx, id)
	return args.Error(0)
}

func (m *MockMatchRepository) CreateResult(ctx context.Context, result *entities.MatchResult) error {
	args := m.Called(ctx, result)
	return args.Error(0)
}

func (m *MockMatchRepository) GetResultByMatchID(ctx context.Context, matchID uint) (*entities.MatchResult, error) {
	args := m.Called(ctx, matchID)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*entities.MatchResult), args.Error(1)
}

func (m *MockMatchRepository) UpdateResult(ctx context.Context, result *entities.MatchResult) error {
	args := m.Called(ctx, result)
	return args.Error(0)
}

func (m *MockMatchRepository) SaveResultWithGoals(ctx context.Context, matchID uint, homeScore, awayScore int, goals []*entities.Goal) error {
	args := m.Called(ctx, matchID, homeScore, awayScore, goals)
	return args.Error(0)
}

func (m *MockMatchRepository) CountTeamWins(ctx context.Context, teamID uint, upToDate time.Time) (int64, error) {
	args := m.Called(ctx, teamID, upToDate)
	return args.Get(0).(int64), args.Error(1)
}

// ─── GoalRepository Mock ──────────────────────────────────────────────────────

type MockGoalRepository struct {
	mock.Mock
}

func (m *MockGoalRepository) CreateBatch(ctx context.Context, goals []*entities.Goal) error {
	args := m.Called(ctx, goals)
	return args.Error(0)
}

func (m *MockGoalRepository) FindByMatchID(ctx context.Context, matchID uint) ([]*entities.Goal, error) {
	args := m.Called(ctx, matchID)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]*entities.Goal), args.Error(1)
}

func (m *MockGoalRepository) GetTopScorersByMatch(ctx context.Context, matchID uint) ([]entities.GoalStats, error) {
	args := m.Called(ctx, matchID)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]entities.GoalStats), args.Error(1)
}

func (m *MockGoalRepository) SoftDeleteByMatchID(ctx context.Context, matchID uint) error {
	args := m.Called(ctx, matchID)
	return args.Error(0)
}
