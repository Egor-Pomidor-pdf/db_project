package user

import (
	"errors"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"

	"github.com/Egor-Pomidor-pdf/db_project/common/pickup"
	"github.com/Egor-Pomidor-pdf/db_project/identity-service/internal/app/middleware"
	users "github.com/Egor-Pomidor-pdf/db_project/identity-service/internal/application/service/user"
	"github.com/Egor-Pomidor-pdf/db_project/identity-service/internal/domain/entity"
	"github.com/Egor-Pomidor-pdf/db_project/identity-service/internal/pkg/terror"
)

type Handler struct {
	service *users.Service
}

func New(service *users.Service) *Handler { return &Handler{service: service} }

func (h *Handler) Routes(router *gin.RouterGroup) {
	router.GET("/me", h.profile)
	router.PATCH("/me/profile", h.updateProfile)
	router.GET("/me/addresses", h.listAddresses)
	router.POST("/me/addresses", h.addAddress)
	router.DELETE("/me/addresses/:id", h.deleteAddress)
}

type profileResponse struct {
	ID        uuid.UUID `json:"id"`
	Email     string    `json:"email"`
	Phone     *string   `json:"phone"`
	FirstName string    `json:"first_name"`
	LastName  string    `json:"last_name"`
	CreatedAt time.Time `json:"created_at"`
}

type addressResponse struct {
	ID            uuid.UUID `json:"id"`
	PickupPointID uuid.UUID `json:"pickup_point_id"`
}

func profileDTO(user *entity.User) profileResponse {
	return profileResponse{ID: user.ID, Email: user.Email, Phone: user.Phone, FirstName: user.FirstName, LastName: user.LastName, CreatedAt: user.CreatedAt}
}

func addressDTO(address entity.UserAddress) addressResponse {
	return addressResponse{ID: address.ID, PickupPointID: address.PickupPointID}
}

func userID(ctx *gin.Context) uuid.UUID {
	id, _ := uuid.Parse(ctx.GetString(middleware.UserIDKey))
	return id
}

func addressID(ctx *gin.Context) (uuid.UUID, bool) {
	id, err := uuid.Parse(ctx.Param("id"))
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "invalid address ID"})
	}
	return id, err == nil
}

func (h *Handler) profile(ctx *gin.Context) {
	user, err := h.service.Profile(ctx.Request.Context(), userID(ctx))
	if err != nil {
		respondError(ctx, err)
		return
	}
	ctx.JSON(http.StatusOK, profileDTO(user))
}

func (h *Handler) updateProfile(ctx *gin.Context) {
	var request struct {
		FirstName *string `json:"first_name"`
		LastName  *string `json:"last_name"`
	}
	if !bind(ctx, &request) {
		return
	}
	user, err := h.service.UpdateProfile(ctx.Request.Context(), userID(ctx), entity.ProfilePatch{
		FirstName: request.FirstName, LastName: request.LastName,
	})
	if err != nil {
		respondError(ctx, err)
		return
	}
	ctx.JSON(http.StatusOK, profileDTO(user))
}

func (h *Handler) listAddresses(ctx *gin.Context) {
	addresses, err := h.service.ListAddresses(ctx.Request.Context(), userID(ctx))
	if err != nil {
		respondError(ctx, err)
		return
	}
	result := make([]addressResponse, 0, len(addresses))
	for _, address := range addresses {
		result = append(result, addressDTO(address))
	}
	ctx.JSON(http.StatusOK, result)
}

func (h *Handler) addAddress(ctx *gin.Context) {
	var request struct {
		PickupPointID uuid.UUID `json:"pickup_point_id"`
	}
	if !bind(ctx, &request) {
		return
	}
	address, err := h.service.AddAddress(ctx.Request.Context(), userID(ctx), request.PickupPointID)
	if err != nil {
		respondError(ctx, err)
		return
	}
	ctx.JSON(http.StatusCreated, addressDTO(*address))
}

func (h *Handler) deleteAddress(ctx *gin.Context) {
	id, ok := addressID(ctx)
	if !ok {
		return
	}
	if err := h.service.DeleteAddress(ctx.Request.Context(), userID(ctx), id); err != nil {
		respondError(ctx, err)
		return
	}
	ctx.Status(http.StatusNoContent)
}

func bind(ctx *gin.Context, request any) bool {
	if err := ctx.ShouldBindJSON(request); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "invalid request body"})
		return false
	}
	return true
}

func respondError(ctx *gin.Context, err error) {
	status := http.StatusInternalServerError
	message := http.StatusText(status)
	if errors.Is(err, pickup.ErrInactive) {
		status, message = 422, err.Error()
	}
	if errors.Is(err, pickup.ErrUnavailable) {
		status, message = 503, err.Error()
	}
	var typed *terror.Error
	if errors.As(err, &typed) {
		switch typed.Type {
		case "BAD_REQUEST":
			status, message = http.StatusBadRequest, typed.Message
		case "NOT_FOUND":
			status, message = http.StatusNotFound, typed.Message
		}
	}
	ctx.JSON(status, gin.H{"error": message})
}
