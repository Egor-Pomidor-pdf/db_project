package refresh

import (
	"context"
	"fmt"
	"time"

	"github.com/Egor-Pomidor-pdf/db_project/identity-service/internal/domain/entity"
	"github.com/Egor-Pomidor-pdf/db_project/identity-service/internal/pkg/jwt"
	"github.com/Egor-Pomidor-pdf/db_project/identity-service/internal/pkg/terror"
)

// SessionManager interface for session operations
type SessionManager interface {
	Get(ctx context.Context, sessionID string) (*entity.Session, error)
	RotateRefresh(ctx context.Context, session *entity.Session, fingerprint, incoming, next string, grace time.Duration) error
}

// Service handles refresh use case
type Service struct {
	sessions SessionManager
	jwt      *jwt.Manager
}

// NewService creates a new refresh service
func NewService(
	sessions SessionManager,
	jwtManager *jwt.Manager,
) *Service {
	return &Service{
		sessions: sessions,
		jwt:      jwtManager,
	}
}

// DTO for refresh input
type RefreshDTO struct {
	RefreshToken string
	Fingerprint  string
}

// Result contains refresh result
type Result struct {
	AccessToken      string
	RefreshToken     string
	TokenType        string
	ExpiresIn        int64
	ExpiresAt        string
	RefreshExpiresAt string
	UserID           string
}

// Refresh validates refresh token and creates new tokens
func (s *Service) Refresh(ctx context.Context, dto RefreshDTO) (*Result, error) {
	sessionID, randomPart, err := s.jwt.ParseRefreshToken(dto.RefreshToken)
	if err != nil {
		return nil, terror.NewUnauthorizedErr("invalid refresh token", err)
	}
	session, err := s.sessions.Get(ctx, sessionID)
	if err != nil {
		return nil, err
	}
	if !session.IsActive() {
		return nil, terror.NewUnauthorizedErr("session expired", nil)
	}

	refreshToken, err := s.jwt.GenerateRefreshToken(session.ID)
	if err != nil {
		return nil, fmt.Errorf("generate refresh token: %w", err)
	}
	accessToken, err := s.jwt.GenerateAccessToken(session.ID, session.UserID)
	if err != nil {
		return nil, fmt.Errorf("generate access token: %w", err)
	}

	_, nextPart, _ := s.jwt.ParseRefreshToken(refreshToken)
	err = s.sessions.RotateRefresh(ctx, session, s.jwt.HashFingerprint(dto.Fingerprint),
		s.jwt.HashRefreshToken(randomPart), s.jwt.HashRefreshToken(nextPart), s.jwt.GracePeriod())
	if err != nil {
		return nil, err
	}

	return &Result{
		AccessToken: accessToken, RefreshToken: refreshToken, TokenType: "Bearer",
		ExpiresIn: int64(s.jwt.AccessTTL().Seconds()), ExpiresAt: s.jwt.ExpiresAt(),
		RefreshExpiresAt: session.ExpiresAt.Format(time.RFC3339), UserID: session.UserID,
	}, nil
}
