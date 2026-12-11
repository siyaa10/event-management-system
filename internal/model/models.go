package model

import "time"

// Venue request
type CreateVenueRequest struct {
	Name        string `json:"name"`
	Address     string `json:"address"`
	MaxCapacity int    `json:"max_capacity"`
}

// Event requests
type CreateEventRequest struct {
	Name          string    `json:"name"`
	Description   string    `json:"description"`
	EventDate     time.Time `json:"event_date"`
	StartTime     string    `json:"start_time"`
	EndTime       string    `json:"end_time"`
	VenueID       int       `json:"venue_id"`
	TotalCapacity int       `json:"total_capacity"`
}

type UpdateEventRequest struct {
	Name          string `json:"name"`
	Description   string `json:"description"`
	TotalCapacity int    `json:"total_capacity"`
}

// Attendee request
type AttendeeRequest struct {
	Name  string `json:"name"`
	Email string `json:"email"`
	Phone string `json:"phone_number"`
}

// Booking request
type CreateBookingRequest struct {
	AttendeeID int `json:"attendee_id"`
	EventID    int `json:"event_id"`
	Tickets    int `json:"number_of_tickets"`
}

// Pagination parameters
type PaginationRequest struct {
	Page  int `form:"page"`
	Limit int `form:"limit"`
}
