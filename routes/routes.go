package routes

import (
	"event-management-system/ent"
	"event-management-system/internal/handler"
	"event-management-system/internal/repository"
	"event-management-system/internal/service"

	"github.com/gin-gonic/gin"
)

func RegisterRoutes(router *gin.Engine, client *ent.Client) {
	// Repositories
	venueRepo := repository.NewVenueRepository(client)
	eventRepo := repository.NewEventRepository(client)
	attendeeRepo := repository.NewAttendeeRepository(client)
	bookingRepo := repository.NewBookingRepository(client)

	// Services
	venueService := service.NewVenueService(venueRepo)
	eventService := service.NewEventService(eventRepo, venueRepo)
	attendeeService := service.NewAttendeeService(attendeeRepo)
	bookingService := service.NewBookingService(bookingRepo)

	// Handlers
	venueHandler := handler.NewVenueHandler(venueService)
	eventHandler := handler.NewEventHandler(eventService)
	attendeeHandler := handler.NewAttendeeHandler(attendeeService)
	bookingHandler := handler.NewBookingHandler(bookingService)

	api := router.Group("/api")

	// Venue routes
	venues := api.Group("/venues")
	{
		venues.POST("", venueHandler.Create)
		venues.GET("", venueHandler.GetAll)
		venues.GET("/:id", venueHandler.GetByID)
		venues.PUT("/:id", venueHandler.Update)
		venues.DELETE("/:id", venueHandler.Delete)
	}

	// Event routes
	events := api.Group("/events")
	{
		events.POST("", eventHandler.Create)
		events.GET("", eventHandler.GetAll)
		events.GET("/:id", eventHandler.GetByID)
		events.PUT("/:id", eventHandler.Update)
		events.DELETE("/:id", eventHandler.Delete)
		events.GET("/upcoming", eventHandler.GetUpcoming)
		events.GET("/available", eventHandler.GetAvailable)
		events.GET("/fully-booked", eventHandler.GetFullyBooked)
	}

	// Attendee routes
	attendees := api.Group("/attendees")
	{
		attendees.POST("", attendeeHandler.Register)
		attendees.GET("", attendeeHandler.GetAll)
		attendees.GET("/:id", attendeeHandler.GetByID)
		attendees.PUT("/:id", attendeeHandler.Update)
	}

	// Booking routes
	bookings := api.Group("/bookings")
	{
		bookings.POST("", bookingHandler.Create)
		bookings.GET("/:id", bookingHandler.GetByID)
		bookings.GET("/attendee/:attendeeId", bookingHandler.GetByAttendee)
		bookings.GET("/event/:eventId", bookingHandler.GetByEvent)
		bookings.PATCH("/:id/cancel", bookingHandler.Cancel)
		bookings.GET("/event-ticket-totals", bookingHandler.GetTotalTicketsPerEvent)
		bookings.GET("/attendees-with-max-tickets", bookingHandler.GetAttendeesWithMaxTickets)
	}
}
