package services

import (
	"context"
	"errors"
	"fmt"
	"time"

	"test-ayo/internal/config"
	"test-ayo/internal/domain/entities"
	domainrepo "test-ayo/internal/domain/repositories"

	"github.com/golang-jwt/jwt/v5"
	"golang.org/x/crypto/bcrypt"
)

type Claims struct {
	UserID    uint `json:"user_id"`
	SessionID uint `json:"session_id"`
	jwt.RegisteredClaims
}

type AuthService interface {
	Register(ctx context.Context, name, email, password string) (*entities.User, error)
	Login(ctx context.Context, email, password string) (string, *entities.User, error)
	ValidateToken(ctx context.Context, tokenString string) (*entities.User, uint, error)
	Logout(ctx context.Context, sessionID uint) error
}

type authService struct {
	userRepo    domainrepo.UserRepository
	sessionRepo domainrepo.UserSessionRepository
	cfg         *config.Config
}

func NewAuthService(
	userRepo domainrepo.UserRepository,
	sessionRepo domainrepo.UserSessionRepository,
	cfg *config.Config,
) AuthService {
	return &authService{
		userRepo:    userRepo,
		sessionRepo: sessionRepo,
		cfg:         cfg,
	}
}

func (s *authService) Register(ctx context.Context, name, email, password string) (*entities.User, error) {
	existing, err := s.userRepo.FindByEmail(ctx, email)
	if err == nil && existing != nil {
		return nil, errors.New("email already registered")
	}

	hashed, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return nil, fmt.Errorf("failed to hash password: %w", err)
	}

	user := &entities.User{
		Name:         name,
		Email:        email,
		PasswordHash: string(hashed),
	}

	if err := s.userRepo.Create(ctx, user); err != nil {
		return nil, fmt.Errorf("failed to create user: %w", err)
	}

	return user, nil
}

func (s *authService) Login(ctx context.Context, email, password string) (string, *entities.User, error) {
	user, err := s.userRepo.FindByEmail(ctx, email)
	if err != nil {
		return "", nil, errors.New("invalid credentials")
	}

	if err := bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(password)); err != nil {
		return "", nil, errors.New("invalid credentials")
	}

	session := &entities.UserSession{
		UserID:    user.ID,
		ExpiresAt: time.Now().Add(s.cfg.JWT.Expiration),
	}

	if err := s.sessionRepo.Create(ctx, session); err != nil {
		return "", nil, fmt.Errorf("failed to create session: %w", err)
	}

	tokenString, err := s.generateJWT(user.ID, session.ID, session.ExpiresAt)
	if err != nil {
		return "", nil, fmt.Errorf("failed to sign token: %w", err)
	}

	return tokenString, user, nil
}

func (s *authService) ValidateToken(ctx context.Context, tokenString string) (*entities.User, uint, error) {
	claims := &Claims{}
	token, err := jwt.ParseWithClaims(tokenString, claims, func(t *jwt.Token) (interface{}, error) {
		if _, ok := t.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, errors.New("unexpected signing method")
		}
		return []byte(s.cfg.JWT.Secret), nil
	})

	if err != nil || !token.Valid {
		return nil, 0, errors.New("invalid token")
	}

	session, err := s.sessionRepo.FindByID(ctx, claims.SessionID)
	if err != nil {
		return nil, 0, errors.New("session not found or expired")
	}

	if time.Now().After(session.ExpiresAt) {
		return nil, 0, errors.New("session expired")
	}

	user, err := s.userRepo.FindByID(ctx, claims.UserID)
	if err != nil {
		return nil, 0, errors.New("user not found")
	}

	return user, session.ID, nil
}

func (s *authService) Logout(ctx context.Context, sessionID uint) error {
	return s.sessionRepo.Delete(ctx, sessionID)
}

func (s *authService) generateJWT(userID, sessionID uint, expiresAt time.Time) (string, error) {
	claims := &Claims{
		UserID:    userID,
		SessionID: sessionID,
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(expiresAt),
			IssuedAt:  jwt.NewNumericDate(time.Now()),
		},
	}
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString([]byte(s.cfg.JWT.Secret))
}
