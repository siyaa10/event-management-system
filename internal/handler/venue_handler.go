package handler

import (
	"net/http"
	"strconv"

	"event-management-system/internal/service"

	"github.com/gin-gonic/gin"
)

type VenueHandler struct {
	service service.VenueService
}

func NewVenueHandler(s service.VenueService) *VenueHandler {
	return &VenueHandler{service: s}
}

func (h *VenueHandler) Create(c *gin.Context) {
	var req struct {
		Name        string `json:"name"`
		Address     string `json:"address"`
		MaxCapacity int    `json:"max_capacity"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid request body"})
		return
	}

	venue, err := h.service.Create(c.Request.Context(), req.Name, req.Address, req.MaxCapacity)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, venue)
}

func (h *VenueHandler) GetAll(c *gin.Context) {
	venues, err := h.service.GetAll(c.Request.Context())
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, venues)
}

func (h *VenueHandler) GetByID(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid venue ID"})
		return
	}

	venue, err := h.service.GetByID(c.Request.Context(), id)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, venue)
}

func (h *VenueHandler) Update(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid venue ID"})
		return
	}

	var req struct {
		Name        string `json:"name"`
		Address     string `json:"address"`
		MaxCapacity int    `json:"max_capacity"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid request body"})
		return
	}

	venue, err := h.service.Update(c.Request.Context(), id, req.Name, req.Address, req.MaxCapacity)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, venue)
}

func (h *VenueHandler) Delete(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid venue ID"})
		return
	}

	if err := h.service.Delete(c.Request.Context(), id); err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "venue deleted successfully"})
}
