package services_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"test-ayo/internal/config"
	"test-ayo/internal/domain/entities"
	"test-ayo/internal/mocks"
	"test-ayo/internal/services"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"golang.org/x/crypto/bcrypt"
)

func newTestConfig() *config.Config {
	return &config.Config{
		JWT: config.JWTConfig{
			Secret:     "test-secret-key-minimum-length",
			Expiration: 24 * time.Hour,
		},
	}
}

// ─── Register ─────────────────────────────────────────────────────────────────

func TestAuthService_Register_Success(t *testing.T) {
	userRepo := new(mocks.MockUserRepository)
	sessionRepo := new(mocks.MockUserSessionRepository)
	svc := services.NewAuthService(userRepo, sessionRepo, newTestConfig())

	ctx := context.Background()
	userRepo.On("FindByEmail", ctx, "user@example.com").Return(nil, errors.New("not found"))
	userRepo.On("Create", ctx, mock.AnythingOfType("*entities.User")).Return(nil)

	user, err := svc.Register(ctx, "Alice", "user@example.com", "password123")

	assert.NoError(t, err)
	assert.NotNil(t, user)
	assert.Equal(t, "Alice", user.Name)
	assert.Equal(t, "user@example.com", user.Email)
	userRepo.AssertExpectations(t)
}

func TestAuthService_Register_EmailAlreadyRegistered(t *testing.T) {
	userRepo := new(mocks.MockUserRepository)
	sessionRepo := new(mocks.MockUserSessionRepository)
	svc := services.NewAuthService(userRepo, sessionRepo, newTestConfig())

	ctx := context.Background()
	existing := &entities.User{ID: 1, Email: "user@example.com"}
	userRepo.On("FindByEmail", ctx, "user@example.com").Return(existing, nil)

	_, err := svc.Register(ctx, "Alice", "user@example.com", "password123")

	assert.EqualError(t, err, "email already registered")
	userRepo.AssertExpectations(t)
}

func TestAuthService_Register_RepoCreateFails(t *testing.T) {
	userRepo := new(mocks.MockUserRepository)
	sessionRepo := new(mocks.MockUserSessionRepository)
	svc := services.NewAuthService(userRepo, sessionRepo, newTestConfig())

	ctx := context.Background()
	userRepo.On("FindByEmail", ctx, "user@example.com").Return(nil, errors.New("not found"))
	userRepo.On("Create", ctx, mock.AnythingOfType("*entities.User")).Return(errors.New("db error"))

	_, err := svc.Register(ctx, "Alice", "user@example.com", "password123")

	assert.Error(t, err)
	assert.Contains(t, err.Error(), "failed to create user")
}

// ─── Login ────────────────────────────────────────────────────────────────────

func TestAuthService_Login_Success(t *testing.T) {
	userRepo := new(mocks.MockUserRepository)
	sessionRepo := new(mocks.MockUserSessionRepository)
	svc := services.NewAuthService(userRepo, sessionRepo, newTestConfig())

	ctx := context.Background()
	hashed, _ := bcrypt.GenerateFromPassword([]byte("password123"), bcrypt.MinCost)
	user := &entities.User{ID: 1, Name: "Alice", Email: "user@example.com", PasswordHash: string(hashed)}

	userRepo.On("FindByEmail", ctx, "user@example.com").Return(user, nil)
	sessionRepo.On("Create", ctx, mock.AnythingOfType("*entities.UserSession")).Return(nil)

	token, retUser, err := svc.Login(ctx, "user@example.com", "password123")

	assert.NoError(t, err)
	assert.NotEmpty(t, token)
	assert.Equal(t, uint(1), retUser.ID)
	userRepo.AssertExpectations(t)
	sessionRepo.AssertExpectations(t)
}

func TestAuthService_Login_UserNotFound(t *testing.T) {
	userRepo := new(mocks.MockUserRepository)
	sessionRepo := new(mocks.MockUserSessionRepository)
	svc := services.NewAuthService(userRepo, sessionRepo, newTestConfig())

	ctx := context.Background()
	userRepo.On("FindByEmail", ctx, "nobody@example.com").Return(nil, errors.New("not found"))

	_, _, err := svc.Login(ctx, "nobody@example.com", "password123")

	assert.EqualError(t, err, "invalid credentials")
}

func TestAuthService_Login_WrongPassword(t *testing.T) {
	userRepo := new(mocks.MockUserRepository)
	sessionRepo := new(mocks.MockUserSessionRepository)
	svc := services.NewAuthService(userRepo, sessionRepo, newTestConfig())

	ctx := context.Background()
	hashed, _ := bcrypt.GenerateFromPassword([]byte("correct"), bcrypt.MinCost)
	user := &entities.User{ID: 1, Email: "user@example.com", PasswordHash: string(hashed)}
	userRepo.On("FindByEmail", ctx, "user@example.com").Return(user, nil)

	_, _, err := svc.Login(ctx, "user@example.com", "wrong")

	assert.EqualError(t, err, "invalid credentials")
}

func TestAuthService_Login_SessionCreateFails(t *testing.T) {
	userRepo := new(mocks.MockUserRepository)
	sessionRepo := new(mocks.MockUserSessionRepository)
	svc := services.NewAuthService(userRepo, sessionRepo, newTestConfig())

	ctx := context.Background()
	hashed, _ := bcrypt.GenerateFromPassword([]byte("password123"), bcrypt.MinCost)
	user := &entities.User{ID: 1, Email: "user@example.com", PasswordHash: string(hashed)}
	userRepo.On("FindByEmail", ctx, "user@example.com").Return(user, nil)
	sessionRepo.On("Create", ctx, mock.AnythingOfType("*entities.UserSession")).Return(errors.New("db error"))

	_, _, err := svc.Login(ctx, "user@example.com", "password123")

	assert.Error(t, err)
	assert.Contains(t, err.Error(), "failed to create session")
}

// ─── Logout ───────────────────────────────────────────────────────────────────

func TestAuthService_Logout_Success(t *testing.T) {
	userRepo := new(mocks.MockUserRepository)
	sessionRepo := new(mocks.MockUserSessionRepository)
	svc := services.NewAuthService(userRepo, sessionRepo, newTestConfig())

	ctx := context.Background()
	sessionRepo.On("Delete", ctx, uint(5)).Return(nil)

	err := svc.Logout(ctx, 5)

	assert.NoError(t, err)
	sessionRepo.AssertExpectations(t)
}

func TestAuthService_Logout_SessionNotFound(t *testing.T) {
	userRepo := new(mocks.MockUserRepository)
	sessionRepo := new(mocks.MockUserSessionRepository)
	svc := services.NewAuthService(userRepo, sessionRepo, newTestConfig())

	ctx := context.Background()
	sessionRepo.On("Delete", ctx, uint(99)).Return(errors.New("session not found"))

	err := svc.Logout(ctx, 99)

	assert.Error(t, err)
}

// ─── ValidateToken ────────────────────────────────────────────────────────────

func TestAuthService_ValidateToken_Success(t *testing.T) {
	userRepo := new(mocks.MockUserRepository)
	sessionRepo := new(mocks.MockUserSessionRepository)
	cfg := newTestConfig()
	svc := services.NewAuthService(userRepo, sessionRepo, cfg)

	ctx := context.Background()

	// First login to generate a real JWT
	hashed, _ := bcrypt.GenerateFromPassword([]byte("password123"), bcrypt.MinCost)
	user := &entities.User{ID: 1, Name: "Alice", Email: "user@example.com", PasswordHash: string(hashed)}
	userRepo.On("FindByEmail", ctx, "user@example.com").Return(user, nil)
	sessionRepo.On("Create", ctx, mock.AnythingOfType("*entities.UserSession")).
		Run(func(args mock.Arguments) {
			s := args.Get(1).(*entities.UserSession)
			s.ID = 10
		}).Return(nil)

	token, _, err := svc.Login(ctx, "user@example.com", "password123")
	assert.NoError(t, err)

	// Now validate
	session := &entities.UserSession{ID: 10, UserID: 1, ExpiresAt: time.Now().Add(1 * time.Hour)}
	sessionRepo.On("FindByID", ctx, uint(10)).Return(session, nil)
	userRepo.On("FindByID", ctx, uint(1)).Return(user, nil)

	retUser, sessionID, err := svc.ValidateToken(ctx, token)

	assert.NoError(t, err)
	assert.Equal(t, uint(1), retUser.ID)
	assert.Equal(t, uint(10), sessionID)
}

func TestAuthService_ValidateToken_InvalidToken(t *testing.T) {
	userRepo := new(mocks.MockUserRepository)
	sessionRepo := new(mocks.MockUserSessionRepository)
	svc := services.NewAuthService(userRepo, sessionRepo, newTestConfig())

	ctx := context.Background()
	_, _, err := svc.ValidateToken(ctx, "this.is.not.a.valid.token")

	assert.EqualError(t, err, "invalid token")
}

func TestAuthService_ValidateToken_SessionExpired(t *testing.T) {
	userRepo := new(mocks.MockUserRepository)
	sessionRepo := new(mocks.MockUserSessionRepository)
	cfg := newTestConfig()
	svc := services.NewAuthService(userRepo, sessionRepo, cfg)

	ctx := context.Background()

	hashed, _ := bcrypt.GenerateFromPassword([]byte("password123"), bcrypt.MinCost)
	user := &entities.User{ID: 1, Email: "user@example.com", PasswordHash: string(hashed)}
	userRepo.On("FindByEmail", ctx, "user@example.com").Return(user, nil)
	sessionRepo.On("Create", ctx, mock.AnythingOfType("*entities.UserSession")).
		Run(func(args mock.Arguments) {
			s := args.Get(1).(*entities.UserSession)
			s.ID = 20
		}).Return(nil)

	token, _, _ := svc.Login(ctx, "user@example.com", "password123")

	// Return an already-expired session
	expiredSession := &entities.UserSession{ID: 20, UserID: 1, ExpiresAt: time.Now().Add(-1 * time.Hour)}
	sessionRepo.On("FindByID", ctx, uint(20)).Return(expiredSession, nil)

	_, _, err := svc.ValidateToken(ctx, token)

	assert.EqualError(t, err, "session expired")
}
