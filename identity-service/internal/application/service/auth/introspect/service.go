package introspect

import (
	"context"
	"github.com/Egor-Pomidor-pdf/db_project/identity-service/internal/domain/entity"
	"log/slog"

	"github.com/Egor-Pomidor-pdf/db_project/identity-service/internal/pkg/jwt"
	"github.com/Egor-Pomidor-pdf/db_project/identity-service/internal/pkg/terror"
)

// SessionChecker interface for session blacklist check
type SessionChecker interface {
	IsBlacklisted(ctx context.Context, jti string) (bool, error)
	Get(ctx context.Context, sessionID string) (*entity.Session, error)
}

// Service handles token introspection
type Service struct {
	sessions SessionChecker
	jwt      *jwt.Manager
}

// NewService creates a new introspect service
func NewService(
	sessions SessionChecker,
	jwtManager *jwt.Manager,
) *Service {
	return &Service{
		sessions: sessions,
		jwt:      jwtManager,
	}
}

// Result contains introspection result
type Result struct {
	Active    bool
	UserID    string
	SessionID string
	ExpiresAt int64
}

// Introspect validates an access token
func (s *Service) Introspect(ctx context.Context, accessToken string) (*Result, error) {
	claims, err := s.jwt.VerifyAccessToken(accessToken)
	if err != nil {
		slog.DebugContext(ctx, "introspect: invalid token signature")
		return &Result{Active: false}, nil
	}

	blacklisted, err := s.sessions.IsBlacklisted(ctx, claims.ID)
	if err != nil {
		slog.ErrorContext(ctx, "introspect: blacklist check failed", "jti", claims.ID, "error", err)
		return nil, terror.NewInternalErr("check blacklist", err)
	}

	if blacklisted {
		slog.DebugContext(ctx, "introspect: token is blacklisted",
			"jti", claims.ID, "account_id", claims.Subject)
		return &Result{Active: false}, nil
	}

	session, err := s.sessions.Get(ctx, claims.SessionID)
	if terror.IsNotFound(err) {
		return &Result{}, nil
	}
	if err != nil {
		return nil, err
	}
	if !session.IsActive() || session.UserID != claims.Subject {
		return &Result{}, nil
	}

	return &Result{
		Active:    true,
		UserID:    claims.Subject,
		SessionID: claims.SessionID,
		ExpiresAt: claims.ExpiresAt.Unix(),
	}, nil
}
