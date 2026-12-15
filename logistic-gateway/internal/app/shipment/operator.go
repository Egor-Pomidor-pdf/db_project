package shipment

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"

	"github.com/Egor-Pomidor-pdf/db_project/logistic-gateway/internal/app/httpx"
	"github.com/Egor-Pomidor-pdf/db_project/logistic-gateway/internal/app/middleware"
	"github.com/Egor-Pomidor-pdf/db_project/logistic-gateway/internal/domain"
	"github.com/Egor-Pomidor-pdf/db_project/logistic-gateway/internal/domain/entity"
)

func (h *Handler) OperatorRoutes(router *gin.RouterGroup) {
	router.GET("/shipments", h.list)
	router.GET("/shipments/:id", h.get)
	router.GET("/shipments/:id/label", h.label)
	router.POST("/scans", h.scan)
}

func location(c *gin.Context) uuid.UUID { return c.MustGet(middleware.LocationIDKey).(uuid.UUID) }

func (h *Handler) list(c *gin.Context) {
	ships, err := h.service.List(c.Request.Context(), location(c))
	httpx.Respond(c, ships, err)
}

func (h *Handler) loadShipment(c *gin.Context) (entity.Shipment, bool) {
	id, ok := httpx.ParamID(c)
	if !ok {
		return entity.Shipment{}, false
	}
	sh, err := h.service.Get(c.Request.Context(), location(c), id)
	if err != nil {
		httpx.Respond(c, nil, err)
		return entity.Shipment{}, false
	}
	return sh, true
}

func (h *Handler) get(c *gin.Context) {
	if sh, ok := h.loadShipment(c); ok {
		c.JSON(http.StatusOK, sh)
	}
}

func (h *Handler) label(c *gin.Context) {
	ship, ok := h.loadShipment(c)
	if !ok {
		return
	}
	svg, err := label(ship.Barcode)
	if err != nil {
		httpx.Respond(c, nil, err)
		return
	}
	c.Data(http.StatusOK, "image/svg+xml", svg)
}

func (h *Handler) scan(c *gin.Context) {
	var in entity.Scan
	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, 4096)
	if c.ShouldBindJSON(&in) != nil {
		httpx.Respond(c, nil, domain.Invalid)
		return
	}
	e, err := h.service.Scan(c.Request.Context(), location(c), in)
	httpx.Respond(c, gin.H{"shipment_id": e.ShipmentID, "status": e.To, "version": e.Version}, err)
}
