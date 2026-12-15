package httpx

import (
	"errors"
	"log/slog"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"

	"github.com/Egor-Pomidor-pdf/db_project/common/identity"
	"github.com/Egor-Pomidor-pdf/db_project/logistic-gateway/internal/domain"
)

func ParamID(c *gin.Context) (uuid.UUID, bool) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		Respond(c, nil, domain.Invalid)
	}
	return id, err == nil
}

func Respond(c *gin.Context, data any, err error) {
	if err == nil {
		c.JSON(200, data)
		return
	}
	status := 500
	switch {
	case errors.Is(err, domain.Invalid):
		status = 400
	case errors.Is(err, identity.ErrUnauthorized):
		status = 401
	case errors.Is(err, domain.Forbidden):
		status = 403
	case errors.Is(err, domain.NotFound):
		status = 404
	case errors.Is(err, domain.Conflict):
		status = 409
	case errors.Is(err, domain.InvalidCode):
		status = 422
	case errors.Is(err, domain.Limited):
		status = 429
	case errors.Is(err, identity.ErrUnavailable):
		status = 503
	default:
		slog.Error("logistics request failed", "error", err)
	}
	c.JSON(status, gin.H{"error": http.StatusText(status)})
}
