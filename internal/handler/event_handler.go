package handler

import (
	"net/http"
	"strconv"
	"time"

	"event-management-system/internal/service"

	"github.com/gin-gonic/gin"
)

type EventHandler struct {
	service service.EventService
}

func NewEventHandler(s service.EventService) *EventHandler {
	return &EventHandler{service: s}
}

func (h *EventHandler) Create(c *gin.Context) {
	var req struct {
		Name          string `json:"name"`
		Description   string `json:"description"`
		EventDate     string `json:"event_date"`
		StartTime     string `json:"start_time"`
		EndTime       string `json:"end_time"`
		VenueID       int    `json:"venue_id"`
		TotalCapacity int    `json:"total_capacity"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid request body"})
		return
	}

	eventDate, err := time.Parse("2006-01-02", req.EventDate)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "event_date must use YYYY-MM-DD format"})
		return
	}

	event, err := h.service.Create(c.Request.Context(), req.Name, req.Description, eventDate, req.StartTime, req.EndTime, req.VenueID, req.TotalCapacity)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, event)
}

func (h *EventHandler) GetAll(c *gin.Context) {
	name := c.Query("name")
	status := c.Query("status")

	var date *time.Time
	dateValue := c.Query("date")

	if dateValue != "" {
		parsedDate, err := time.Parse("2006-01-02", dateValue)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "date must use YYYY-MM-DD format"})
			return
		}
		date = &parsedDate
	}

	page, err := strconv.Atoi(c.DefaultQuery("page", "1"))
	if err != nil || page <= 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "page must be a positive number"})
		return
	}

	limit, err := strconv.Atoi(c.DefaultQuery("limit", "10"))
	if err != nil || limit <= 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "limit must be a positive number"})
		return
	}

	events, err := h.service.List(c.Request.Context(), name, status, date, page, limit)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"page":   page,
		"limit":  limit,
		"events": events,
	})
}

func (h *EventHandler) GetByID(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid event ID"})
		return
	}

	event, err := h.service.GetByID(c.Request.Context(), id)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, event)
}

func (h *EventHandler) Update(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid event ID"})
		return
	}

	var req struct {
		Name          string `json:"name"`
		Description   string `json:"description"`
		EventDate     string `json:"event_date"`
		StartTime     string `json:"start_time"`
		EndTime       string `json:"end_time"`
		TotalCapacity int    `json:"total_capacity"`
		VenueID       int    `json:"venue_id"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid request body"})
		return
	}

	date, err := time.Parse("2006-01-02", req.EventDate)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid event date; use YYYY-MM-DD"})
		return
	}

	event, err := h.service.Update(
		c.Request.Context(),
		id,
		req.Name,
		req.Description,
		date,
		req.StartTime,
		req.EndTime,
		req.TotalCapacity,
		req.VenueID,
	)

	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, event)
}

func (h *EventHandler) Delete(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid event ID"})
		return
	}

	if err := h.service.Delete(c.Request.Context(), id); err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "event deleted successfully"})
}

func (h *EventHandler) GetUpcoming(c *gin.Context) {
	events, err := h.service.GetUpcoming(c.Request.Context())
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, events)
}

func (h *EventHandler) GetAvailable(c *gin.Context) {
	events, err := h.service.GetAvailable(c.Request.Context())
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, events)
}

func (h *EventHandler) GetFullyBooked(c *gin.Context) {
	events, err := h.service.GetFullyBooked(c.Request.Context())
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, events)
}
