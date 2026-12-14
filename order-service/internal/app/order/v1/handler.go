package v1

import (
	"errors"
	"log/slog"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"

	app "github.com/meindokuse/cloud-drive/order-service/internal/application/service/order"
	"github.com/meindokuse/cloud-drive/order-service/internal/domain"
	"github.com/meindokuse/cloud-drive/order-service/internal/infrastructure/gateway/identity"
)

type Handler struct {
	orders   *app.Service
	identity *identity.Client
}

func Routes(r *gin.Engine, orders *app.Service, client *identity.Client) {
	h := Handler{orders, client}
	g := r.Group("/orders", h.authenticate)
	g.POST("", h.create)
	g.GET("/:id", h.get)
}

func (h Handler) authenticate(c *gin.Context) {
	id, err := h.identity.User(c.Request.Context(), c.GetHeader("Authorization"))
	if err != nil {
		respondError(c, err)
		c.Abort()
		return
	}
	c.Set("user_id", id)
	c.Next()
}

func (h Handler) create(c *gin.Context) {
	var request struct {
		Address uuid.UUID `json:"address_id"`
		Items   []struct {
			VariantID int64 `json:"variant_id"`
			Quantity  int64 `json:"quantity"`
		} `json:"items"`
	}
	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, 1<<20)
	if err := c.ShouldBindJSON(&request); err != nil || request.Address == uuid.Nil || len(request.Items) == 0 {
		respondError(c, domain.ErrInvalid)
		return
	}
	ctx := c.Request.Context()
	owned, err := h.identity.OwnsAddress(ctx, c.GetHeader("Authorization"), request.Address)
	if err != nil {
		respondError(c, err)
		return
	}
	if !owned {
		respondError(c, domain.ErrNotFound)
		return
	}
	lines := make([]domain.Line, 0, len(request.Items))
	for _, line := range request.Items {
		lines = append(lines, domain.Line{VariantID: line.VariantID, Quantity: line.Quantity})
	}
	o, err := h.orders.Create(ctx, c.MustGet("user_id").(uuid.UUID), request.Address, lines)
	if err != nil {
		respondError(c, err)
		return
	}
	c.Header("Location", "/orders/"+o.ID.String())
	c.JSON(http.StatusCreated, response(o))
}

func (h Handler) get(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		respondError(c, domain.ErrInvalid)
		return
	}
	o, err := h.orders.Get(c.Request.Context(), c.MustGet("user_id").(uuid.UUID), id)
	if err != nil {
		respondError(c, err)
		return
	}
	c.JSON(http.StatusOK, response(o))
}

func response(o *domain.Order) gin.H {
	items := make([]gin.H, 0, len(o.Items))
	for _, i := range o.Items {
		items = append(items, gin.H{"id": i.ID, "article": i.Article, "variant_id": i.VariantID, "quantity": i.Quantity, "price": i.Price})
	}
	history := make([]gin.H, 0, len(o.History))
	for _, h := range o.History {
		history = append(history, gin.H{"status": h.Status, "changed_at": h.At})
	}
	return gin.H{"id": o.ID, "user_id": o.UserID, "address_id": o.AddressID, "status": o.Status, "total_amount": o.Total, "created_at": o.CreatedAt, "items": items, "history": history}
}

func respondError(c *gin.Context, err error) {
	status := http.StatusInternalServerError
	switch {
	case errors.Is(err, domain.ErrInvalid):
		status = http.StatusBadRequest
	case errors.Is(err, domain.ErrVariant):
		status = http.StatusUnprocessableEntity
	case errors.Is(err, domain.ErrNotFound):
		status = http.StatusNotFound
	case errors.Is(err, identity.ErrUnauthorized):
		status = http.StatusUnauthorized
	case errors.Is(err, identity.ErrUnavailable), errors.Is(err, app.ErrProductUnavailable):
		status = http.StatusServiceUnavailable
	default:
		slog.Error("order request failed", "error", err)
	}
	c.JSON(status, gin.H{"error": http.StatusText(status)})
}
