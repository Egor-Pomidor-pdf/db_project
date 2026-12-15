package v1

import (
	"crypto/subtle"
	"errors"
	"log/slog"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"

	"github.com/Egor-Pomidor-pdf/db_project/common/events/logistic"
	"github.com/Egor-Pomidor-pdf/db_project/common/identity"
	"github.com/Egor-Pomidor-pdf/db_project/common/pickup"
	app "github.com/Egor-Pomidor-pdf/db_project/order-service/internal/application/service/order"
	"github.com/Egor-Pomidor-pdf/db_project/order-service/internal/domain"
)

type Handler struct {
	orders      *app.Service
	identity    *identity.Client
	points      pickup.Client
	internalKey string
}

func New(orders *app.Service, client *identity.Client, points pickup.Client, internalKey string) *Handler {
	return &Handler{orders: orders, identity: client, points: points, internalKey: internalKey}
}

func (h *Handler) Routes(r *gin.Engine) {
	g := r.Group("/orders", h.authenticate)
	g.POST("", h.create)
	g.GET("/:id", h.get)
	g.GET("/:id/history", h.history)
	g.POST("/:id/cancel", h.cancel)
	r.POST("/internal/orders/handover", h.handover)
}

func (h *Handler) authenticate(c *gin.Context) {
	id, err := h.identity.User(c.Request.Context(), c.GetHeader("Authorization"))
	if err != nil {
		respondError(c, err)
		c.Abort()
		return
	}
	c.Set("user_id", id)
	c.Next()
}

func (h *Handler) create(c *gin.Context) {
	var request struct {
		Point uuid.UUID `json:"pickup_point_id"`
		Items []struct {
			VariantID int64 `json:"variant_id"`
			Quantity  int64 `json:"quantity"`
		} `json:"items"`
	}
	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, 1<<20)
	if err := c.ShouldBindJSON(&request); err != nil || request.Point == uuid.Nil || len(request.Items) == 0 {
		respondError(c, domain.ErrInvalid)
		return
	}
	ctx := c.Request.Context()
	owned, err := h.identity.HasPoint(ctx, c.GetHeader("Authorization"), request.Point)
	if err != nil {
		respondError(c, err)
		return
	}
	if !owned {
		respondError(c, domain.ErrNotFound)
		return
	}
	if err := h.points.Check(ctx, request.Point); err != nil {
		respondError(c, err)
		return
	}
	lines := make([]domain.Line, 0, len(request.Items))
	for _, line := range request.Items {
		lines = append(lines, domain.Line{VariantID: line.VariantID, Quantity: line.Quantity})
	}
	o, err := h.orders.Create(ctx, c.MustGet("user_id").(uuid.UUID), request.Point, lines)
	if err != nil {
		respondError(c, err)
		return
	}
	c.Header("Location", "/orders/"+o.ID.String())
	c.JSON(http.StatusCreated, response(o))
}

func (h *Handler) loadOrder(c *gin.Context) (*domain.Order, error) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		return nil, domain.ErrInvalid
	}
	return h.orders.Get(c.Request.Context(), c.MustGet("user_id").(uuid.UUID), id)
}

func (h *Handler) get(c *gin.Context) {
	o, err := h.loadOrder(c)
	if err != nil {
		respondError(c, err)
		return
	}
	c.JSON(http.StatusOK, response(o))
}

func (h *Handler) history(c *gin.Context) {
	o, err := h.loadOrder(c)
	if err != nil {
		respondError(c, err)
		return
	}
	c.JSON(http.StatusOK, historyResponse(o.History))
}

func historyResponse(changes []domain.Change) []gin.H {
	history := make([]gin.H, 0, len(changes))
	for _, h := range changes {
		history = append(history, gin.H{"status": h.Status, "changed_at": h.At, "version": h.Version, "source": h.Source})
	}
	return history
}

func response(o *domain.Order) gin.H {
	items := make([]gin.H, 0, len(o.Items))
	for _, i := range o.Items {
		items = append(items, gin.H{"id": i.ID, "article": i.Article, "variant_id": i.VariantID, "quantity": i.Quantity, "price": i.Price})
	}
	return gin.H{
		"id": o.ID, "user_id": o.UserID, "pickup_point_id": o.PickupPointID, "warehouse_id": o.WarehouseID,
		"shipment_id": o.ShipmentID, "status_version": o.Version, "shipment_version": o.ShipmentVersion,
		"status": o.Status, "total_amount": o.Total, "created_at": o.CreatedAt,
		"items": items, "history": historyResponse(o.History),
	}
}

func respondError(c *gin.Context, err error) {
	status := http.StatusInternalServerError
	switch {
	case errors.Is(err, domain.ErrInvalid):
		status = http.StatusBadRequest
	case errors.Is(err, domain.ErrConflict):
		status = http.StatusConflict
	case errors.Is(err, domain.ErrVariant), errors.Is(err, pickup.ErrInactive):
		status = http.StatusUnprocessableEntity
	case errors.Is(err, domain.ErrNotFound):
		status = http.StatusNotFound
	case errors.Is(err, identity.ErrUnauthorized):
		status = http.StatusUnauthorized
	case errors.Is(err, pickup.ErrUnavailable), errors.Is(err, identity.ErrUnavailable), errors.Is(err, app.ErrProductUnavailable):
		status = http.StatusServiceUnavailable
	default:
		slog.Error("order request failed", "error", err)
	}
	c.JSON(status, gin.H{"error": http.StatusText(status)})
}

func (h *Handler) cancel(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		respondError(c, domain.ErrInvalid)
		return
	}
	if err = h.orders.Cancel(c.Request.Context(), c.MustGet("user_id").(uuid.UUID), id); err != nil {
		respondError(c, err)
		return
	}
	c.Status(http.StatusNoContent)
}

func (h *Handler) handover(c *gin.Context) {
	key := h.internalKey
	if key == "" || subtle.ConstantTimeCompare([]byte(c.GetHeader("X-Service-Key")), []byte(key)) != 1 {
		c.Status(http.StatusUnauthorized)
		return
	}
	var e logistic.Transition
	if c.ShouldBindJSON(&e) != nil || e.To != logistic.Delivered {
		c.Status(http.StatusBadRequest)
		return
	}
	if err := h.orders.ApplyShipment(c.Request.Context(), e); err != nil {
		respondError(c, err)
		return
	}
	c.Status(http.StatusNoContent)
}
