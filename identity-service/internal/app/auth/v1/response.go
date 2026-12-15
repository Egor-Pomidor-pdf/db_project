package v1

import (
	"errors"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"

	authlogin "github.com/Egor-Pomidor-pdf/db_project/identity-service/internal/application/service/auth/login"
	authrefresh "github.com/Egor-Pomidor-pdf/db_project/identity-service/internal/application/service/auth/refresh"

	"github.com/Egor-Pomidor-pdf/db_project/identity-service/internal/pkg/terror"
)

func (i *Implementation) respondWithTokenPairFromLogin(ctx *gin.Context, statusCode int, result *authlogin.Result) {
	i.respondWithTokenPair(ctx, statusCode, result.AccessToken, result.RefreshToken, result.TokenType, result.ExpiresIn, result.ExpiresAt, result.RefreshExpiresAt, result.UserID)
}

func (i *Implementation) respondWithTokenPairFromRefresh(ctx *gin.Context, statusCode int, result *authrefresh.Result) {
	i.respondWithTokenPair(ctx, statusCode, result.AccessToken, result.RefreshToken, result.TokenType, result.ExpiresIn, result.ExpiresAt, result.RefreshExpiresAt, result.UserID)
}

func (i *Implementation) respondWithTokenPair(
	ctx *gin.Context,
	statusCode int,
	accessToken, refreshToken, tokenType string,
	expiresIn int64,
	expiresAt, refreshExpiresAt, accountID string,
) {
	refreshExpiry, _ := time.Parse(time.RFC3339, refreshExpiresAt)
	refreshMaxAge := int(time.Until(refreshExpiry).Seconds())
	if refreshMaxAge < 1 {
		refreshMaxAge = 1
	}
	i.setRefreshCookie(ctx, refreshToken, refreshMaxAge)

	response := gin.H{
		"access_token":       accessToken,
		"refresh_token":      refreshToken,
		"token_type":         tokenType,
		"expires_in":         expiresIn,
		"expires_at":         expiresAt,
		"refresh_expires_at": refreshExpiresAt,
		"account_id":         accountID,
	}
	ctx.JSON(statusCode, response)
}

func (i *Implementation) setRefreshCookie(ctx *gin.Context, refreshToken string, maxAge int) {
	if maxAge < 0 {
		maxAge = 0
	}

	ctx.SetCookie(
		i.config.RefreshCookieName,
		refreshToken,
		maxAge,
		"/",
		i.config.CookieDomain,
		i.config.CookieSecure,
		true,
	)
}

func (i *Implementation) respondWithError(ctx *gin.Context, err error) {
	statusCode := http.StatusInternalServerError

	if terror.IsNotFound(err) {
		statusCode = http.StatusNotFound
	} else if terror.IsUnauthorized(err) {
		statusCode = http.StatusUnauthorized
	} else if terror.IsConflict(err) {
		statusCode = http.StatusConflict
	} else {
		var e *terror.Error
		if errors.As(err, &e) && e.Type == "BAD_REQUEST" {
			statusCode = http.StatusBadRequest
		}
	}

	message := http.StatusText(statusCode)
	if statusCode != http.StatusInternalServerError {
		var typed *terror.Error
		if errors.As(err, &typed) {
			message = typed.Message
		}
	}
	ctx.JSON(statusCode, gin.H{"error": message})
}

func (i *Implementation) clearRefreshCookie(ctx *gin.Context) {
	ctx.SetCookie(
		i.config.RefreshCookieName,
		"",
		-1,
		"/",
		i.config.CookieDomain,
		i.config.CookieSecure,
		true,
	)
}
