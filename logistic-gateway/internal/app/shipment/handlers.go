package shipment

import (
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"

	"github.com/Egor-Pomidor-pdf/db_project/logistic-gateway/internal/app/httpx"
	"github.com/Egor-Pomidor-pdf/db_project/logistic-gateway/internal/app/middleware"
	shipments "github.com/Egor-Pomidor-pdf/db_project/logistic-gateway/internal/application/service/shipment"
)

type Handler struct {
	service *shipments.Service
}

func New(service *shipments.Service) *Handler { return &Handler{service: service} }

func (h *Handler) CustomerRoutes(router *gin.RouterGroup) {
	router.GET("/:id/tracking", h.tracking)
	router.POST("/:id/pickup-code", h.pickupCode)
}

func (h *Handler) tracking(c *gin.Context) {
	id, ok := httpx.ParamID(c)
	if !ok {
		return
	}
	user := c.MustGet(middleware.UserIDKey).(uuid.UUID)
	data, err := h.service.Tracking(c.Request.Context(), user, id)
	httpx.Respond(c, data, err)
}

func (h *Handler) pickupCode(c *gin.Context) {
	id, ok := httpx.ParamID(c)
	if !ok {
		return
	}
	user := c.MustGet(middleware.UserIDKey).(uuid.UUID)
	code, err := h.service.PickupCode(c.Request.Context(), user, id)
	c.Header("Cache-Control", "no-store")
	httpx.Respond(c, gin.H{"pickup_code": code, "expires_in": 600}, err)
}
