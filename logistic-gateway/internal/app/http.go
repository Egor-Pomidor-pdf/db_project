package app

import (
	"crypto/subtle"
	"errors"
	"fmt"
	"html"
	"log/slog"
	"net/http"
	"strings"

	"github.com/boombuler/barcode/code128"
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"

	"github.com/meindokuse/cloud-drive/common/identity"
	"github.com/meindokuse/cloud-drive/logistic-gateway/internal/application"
	"github.com/meindokuse/cloud-drive/logistic-gateway/internal/domain"
)

func Routes(r *gin.Engine, s *application.Service, identityClient *identity.Client, keys map[string]uuid.UUID) {
	g := r.Group("/logistics")
	g.GET("/pickup-points", func(c *gin.Context) {
		points, err := s.Points(c.Request.Context(), c.Query("city"))
		respond(c, points, err)
	})
	g.GET("/pickup-points/:id", func(c *gin.Context) {
		id, ok := param(c)
		if !ok {
			return
		}
		point, err := s.Point(c.Request.Context(), id)
		respond(c, point, err)
	})
	orders := g.Group("/orders/:id", func(c *gin.Context) {
		user, err := identityClient.User(c.Request.Context(), c.GetHeader("Authorization"))
		if err != nil {
			respond(c, nil, err)
			c.Abort()
			return
		}
		c.Set("user", user)
	})
	orders.GET("/tracking", func(c *gin.Context) {
		id, ok := param(c)
		if !ok {
			return
		}
		data, err := s.Tracking(c.Request.Context(), c.MustGet("user").(uuid.UUID), id)
		respond(c, data, err)
	})
	orders.POST("/pickup-code", func(c *gin.Context) {
		id, ok := param(c)
		if !ok {
			return
		}
		code, err := s.PickupCode(c.Request.Context(), c.MustGet("user").(uuid.UUID), id)
		c.Header("Cache-Control", "no-store")
		respond(c, gin.H{"pickup_code": code, "expires_in": 600}, err)
	})
	operators := g.Group("/operator", func(c *gin.Context) {
		for key, loc := range keys {
			if subtle.ConstantTimeCompare([]byte(key), []byte(c.GetHeader("X-Scanner-Key"))) == 1 {
				c.Set("location", loc)
				return
			}
		}
		c.AbortWithStatus(401)
	})
	operators.GET("/shipments", func(c *gin.Context) {
		ships, err := s.List(c.Request.Context(), c.MustGet("location").(uuid.UUID))
		respond(c, ships, err)
	})
	card := func(c *gin.Context) {
		id, ok := param(c)
		if !ok {
			return
		}
		ship, err := s.Get(c.Request.Context(), c.MustGet("location").(uuid.UUID), id)
		if err != nil || !strings.HasSuffix(c.FullPath(), "/label") {
			respond(c, ship, err)
			return
		}
		svg, err := label(ship.Barcode)
		if err != nil {
			respond(c, nil, err)
			return
		}
		c.Data(200, "image/svg+xml", svg)
	}
	operators.GET("/shipments/:id", card)
	operators.GET("/shipments/:id/label", card)
	operators.POST("/scans", func(c *gin.Context) {
		var in domain.Scan
		c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, 4096)
		if c.ShouldBindJSON(&in) != nil {
			respond(c, nil, domain.Invalid)
			return
		}
		e, err := s.Scan(c.Request.Context(), c.MustGet("location").(uuid.UUID), in)
		respond(c, gin.H{"shipment_id": e.ShipmentID, "status": e.To, "version": e.Version}, err)
	})
}

func label(value string) ([]byte, error) {
	bars, err := code128.Encode(value)
	if err != nil {
		return nil, err
	}
	var svg strings.Builder
	width := bars.Bounds().Dx() + 24
	fmt.Fprintf(&svg, `<svg xmlns="http://www.w3.org/2000/svg" width="%d" height="180" viewBox="0 0 %d 90"><rect width="100%%" height="100%%" fill="white"/><g fill="black">`, width*2, width)
	for x := 0; x < bars.Bounds().Dx(); x++ {
		red, _, _, _ := bars.At(x, 0).RGBA()
		if red == 0 {
			fmt.Fprintf(&svg, `<rect x="%d" y="6" width="1" height="60"/>`, x+12)
		}
	}
	fmt.Fprintf(&svg, `<text x="50%%" y="82" font-family="monospace" font-size="12" text-anchor="middle">%s</text></g></svg>`, html.EscapeString(value))
	return []byte(svg.String()), nil
}

func param(c *gin.Context) (uuid.UUID, bool) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		respond(c, nil, domain.Invalid)
	}
	return id, err == nil
}

func respond(c *gin.Context, data any, err error) {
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
