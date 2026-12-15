package auth

import (
	"github.com/Egor-Pomidor-pdf/db_project/identity-service/internal/application/service/auth/get_sessions"
	"github.com/Egor-Pomidor-pdf/db_project/identity-service/internal/application/service/auth/introspect"
	"github.com/Egor-Pomidor-pdf/db_project/identity-service/internal/application/service/auth/login"
	"github.com/Egor-Pomidor-pdf/db_project/identity-service/internal/application/service/auth/logout"
	"github.com/Egor-Pomidor-pdf/db_project/identity-service/internal/application/service/auth/refresh"
	"github.com/Egor-Pomidor-pdf/db_project/identity-service/internal/application/service/auth/register"
	"github.com/Egor-Pomidor-pdf/db_project/identity-service/internal/application/service/auth/revoke_session"
	"github.com/Egor-Pomidor-pdf/db_project/identity-service/internal/pkg/jwt"
	"github.com/Egor-Pomidor-pdf/db_project/identity-service/internal/pkg/pass"
)

// Registry contains all auth use cases
type Registry struct {
	Login         *login.Service
	Register      *register.Service
	Refresh       *refresh.Service
	Logout        *logout.Service
	Introspect    *introspect.Service
	GetSessions   *get_sessions.Service
	RevokeSession *revoke_session.Service
}

// NewRegistry creates a new auth service registry
type userRepository interface {
	login.UserProvider
	register.UserCreator
}

type sessionRepository interface {
	login.SessionManager
	refresh.SessionManager
	logout.SessionManager
	introspect.SessionChecker
	get_sessions.SessionProvider
	revoke_session.SessionManager
}

func NewRegistry(users userRepository, sessions sessionRepository, jwtManager *jwt.Manager, hasher *pass.Hasher, events register.Publisher) *Registry {
	return &Registry{
		Login:         login.NewService(users, sessions, hasher, jwtManager),
		Register:      register.NewService(users, hasher, events),
		Refresh:       refresh.NewService(sessions, jwtManager),
		Logout:        logout.NewService(sessions, jwtManager),
		Introspect:    introspect.NewService(sessions, jwtManager),
		GetSessions:   get_sessions.NewService(sessions),
		RevokeSession: revoke_session.NewService(sessions),
	}
}
