package pickup

import (
	"github.com/gin-gonic/gin"

	"github.com/Egor-Pomidor-pdf/db_project/logistic-gateway/internal/app/httpx"
	pickups "github.com/Egor-Pomidor-pdf/db_project/logistic-gateway/internal/application/service/pickup"
)

type Handler struct {
	service *pickups.Service
}

func New(service *pickups.Service) *Handler { return &Handler{service: service} }

func (h *Handler) Routes(router *gin.RouterGroup) {
	router.GET("", h.list)
	router.GET("/:id", h.get)
}

func (h *Handler) list(c *gin.Context) {
	points, err := h.service.List(c.Request.Context(), c.Query("city"))
	httpx.Respond(c, points, err)
}

func (h *Handler) get(c *gin.Context) {
	id, ok := httpx.ParamID(c)
	if !ok {
		return
	}
	point, err := h.service.Get(c.Request.Context(), id)
	httpx.Respond(c, point, err)
}
