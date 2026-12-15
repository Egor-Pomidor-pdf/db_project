package logout

import (
	"context"

	"github.com/Egor-Pomidor-pdf/db_project/identity-service/internal/pkg/jwt"
)

type SessionManager interface {
	Revoke(ctx context.Context, sessionID, userID string) error
	RevokeAllByUserID(ctx context.Context, userID string) error
	BlacklistAccessToken(ctx context.Context, jti string, ttl int64) error
}

type Service struct {
	sessions SessionManager
	jwt      *jwt.Manager
}

func NewService(sessions SessionManager, jwtManager *jwt.Manager) *Service {
	return &Service{sessions: sessions, jwt: jwtManager}
}

func (s *Service) Logout(ctx context.Context, accessToken string) error {
	sessionID, userID, jti, expiry, err := s.jwt.ExtractAccessClaims(accessToken)
	if err != nil {
		return err
	}
	if err := s.sessions.Revoke(ctx, sessionID, userID); err != nil {
		return err
	}
	if ttl := expiry - s.jwt.Now().Unix(); ttl > 0 {
		return s.sessions.BlacklistAccessToken(ctx, jti, ttl)
	}
	return nil
}

func (s *Service) LogoutAll(ctx context.Context, userID string) error {
	return s.sessions.RevokeAllByUserID(ctx, userID)
}
