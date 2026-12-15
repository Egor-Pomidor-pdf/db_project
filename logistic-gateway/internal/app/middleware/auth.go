package middleware

import (
	"crypto/subtle"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"

	"github.com/Egor-Pomidor-pdf/db_project/common/identity"
	"github.com/Egor-Pomidor-pdf/db_project/logistic-gateway/internal/app/httpx"
)

const (
	UserIDKey     = "user_id"
	LocationIDKey = "location_id"
)

func RequireUser(client *identity.Client) gin.HandlerFunc {
	return func(c *gin.Context) {
		id, err := client.User(c.Request.Context(), c.GetHeader("Authorization"))
		if err != nil {
			c.Abort()
			httpx.Respond(c, nil, err)
			return
		}
		c.Set(UserIDKey, id)
	}
}

func RequireScanner(keys map[string]uuid.UUID) gin.HandlerFunc {
	return func(c *gin.Context) {
		supplied := []byte(c.GetHeader("X-Scanner-Key"))
		for key, location := range keys {
			if subtle.ConstantTimeCompare([]byte(key), supplied) == 1 {
				c.Set(LocationIDKey, location)
				return
			}
		}
		c.AbortWithStatus(http.StatusUnauthorized)
	}
}
