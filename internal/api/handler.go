package api

import (
	"errors"
	"net/http"

	"order-packs/internal/packer"

	"github.com/gin-gonic/gin"
)

type Handler struct {
	packSizes []int
}

// NewHandler makes a defensive copy of packSizes since slices share underlying memory.
func NewHandler(packSizes []int) *Handler {
	cp := make([]int, len(packSizes))
	copy(cp, packSizes)
	return &Handler{packSizes: cp}
}

func statusFromError(err error) int {
	switch {
	case errors.Is(err, packer.ErrInvalidItems),
		errors.Is(err, packer.ErrNoPackSizes),
		errors.Is(err, packer.ErrInvalidPackSize):
		return http.StatusBadRequest
	case errors.Is(err, packer.ErrNoSolution),
		errors.Is(err, packer.ErrInvalidState):
		return http.StatusInternalServerError
	default:
		return http.StatusInternalServerError
	}
}

func (h *Handler) Calculate(c *gin.Context) {
	var req CalculateRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, ErrorResponse{Error: "invalid request body"})
		return
	}

	result, err := packer.CalculatePacks(req.Items, h.packSizes)
	if err != nil {
		c.JSON(statusFromError(err), ErrorResponse{Error: err.Error()})
		return
	}

	c.JSON(http.StatusOK, ToResponse(result))
}

func (h *Handler) GetPackSizes(c *gin.Context) {
	cp := make([]int, len(h.packSizes))
	copy(cp, h.packSizes)
	c.JSON(http.StatusOK, PackSizesResponse{PackSizes: cp})
}

// DefaultConcurrencyLimit is the default max concurrent requests for /calculate.
const DefaultConcurrencyLimit = 20

func (h *Handler) RegisterRoutes(r *gin.Engine) {
	h.RegisterRoutesWithOptions(r, DefaultConcurrencyLimit)
}

func (h *Handler) RegisterRoutesWithOptions(r *gin.Engine, concurrencyLimit int) {
	api := r.Group("/api")
	api.POST("/calculate", ConcurrencyLimit(concurrencyLimit), h.Calculate)
	api.GET("/pack-sizes", h.GetPackSizes)
}
