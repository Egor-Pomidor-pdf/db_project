package login

import (
	"context"
	"fmt"
	"log/slog"

	"github.com/google/uuid"

	"github.com/Egor-Pomidor-pdf/db_project/identity-service/internal/domain/entity"
	"github.com/Egor-Pomidor-pdf/db_project/identity-service/internal/pkg/jwt"
	"github.com/Egor-Pomidor-pdf/db_project/identity-service/internal/pkg/pass"
	"github.com/Egor-Pomidor-pdf/db_project/identity-service/internal/pkg/terror"
)

const maxSessionsPerUser = 3

// UserProvider interface for user lookup
type UserProvider interface {
	FindByEmail(ctx context.Context, email string) (*entity.User, error)
}

// SessionManager interface for session operations
type SessionManager interface {
	Create(ctx context.Context, session *entity.Session, refreshHash string, limit int) error
}

// Service handles login use case
type Service struct {
	users    UserProvider
	sessions SessionManager
	hasher   *pass.Hasher
	jwt      *jwt.Manager
}

// NewService creates a new login service
func NewService(
	users UserProvider,
	sessions SessionManager,
	hasher *pass.Hasher,
	jwtManager *jwt.Manager,
) *Service {
	return &Service{
		users:    users,
		sessions: sessions,
		hasher:   hasher,
		jwt:      jwtManager,
	}
}

// DTO for login input
type LoginDTO struct {
	Email       string
	Password    string
	Fingerprint string
	IP          string
	UserAgent   string
}

// Result contains login result
type Result struct {
	AccessToken      string
	RefreshToken     string
	TokenType        string
	ExpiresIn        int64
	ExpiresAt        string
	RefreshExpiresAt string
	UserID           string
}

// Login authenticates user and creates session
func (s *Service) Login(ctx context.Context, dto LoginDTO) (*Result, error) {
	user, err := s.users.FindByEmail(ctx, entity.NormalizeEmail(dto.Email))
	if terror.IsNotFound(err) {
		return nil, terror.NewUnauthorizedErr("invalid credentials", nil)
	}
	if err != nil {
		return nil, err
	}

	if err := s.hasher.Compare(user.PasswordHash, dto.Password); err != nil {
		slog.WarnContext(ctx, "login: invalid password", "user_id", user.ID)
		return nil, terror.NewUnauthorizedErr("invalid credentials", err)
	}

	return s.createSessionAndTokens(ctx, user.ID.String(), dto.Fingerprint, dto.IP, dto.UserAgent)
}

func (s *Service) createSessionAndTokens(
	ctx context.Context,
	userID, fingerprint, ip, ua string,
) (*Result, error) {
	sessionID := uuid.NewString()
	fingerprintHash := s.jwt.HashFingerprint(fingerprint)

	session := entity.NewSession(sessionID, userID, fingerprintHash, ip, ua, s.jwt.RefreshTTL())

	// Generate access token
	accessToken, err := s.jwt.GenerateAccessToken(sessionID, userID)
	if err != nil {
		return nil, fmt.Errorf("generate access token: %w", err)
	}

	// Generate refresh token
	refreshToken, err := s.jwt.GenerateRefreshToken(sessionID)
	if err != nil {
		return nil, fmt.Errorf("generate refresh token: %w", err)
	}

	_, randomPart, _ := s.jwt.ParseRefreshToken(refreshToken)
	if err := s.sessions.Create(ctx, session, s.jwt.HashRefreshToken(randomPart), maxSessionsPerUser); err != nil {
		return nil, fmt.Errorf("create session: %w", err)
	}

	return &Result{
		AccessToken:      accessToken,
		RefreshToken:     refreshToken,
		TokenType:        "Bearer",
		ExpiresIn:        int64(s.jwt.AccessTTL().Seconds()),
		ExpiresAt:        s.jwt.ExpiresAt(),
		RefreshExpiresAt: session.ExpiresAt.Format("2006-01-02T15:04:05Z"),
		UserID:           userID,
	}, nil
}
