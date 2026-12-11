package service

import (
	"context"
	"errors"

	"strings"
	"time"

	"event-management-system/ent"
	"event-management-system/internal/repository"
)

type EventService interface {
	GetUpcoming(ctx context.Context) ([]*ent.Event, error)
	GetAvailable(ctx context.Context) ([]*ent.Event, error)
	GetFullyBooked(ctx context.Context) ([]*ent.Event, error)
	Create(ctx context.Context, name, description string, eventDate time.Time, startTime, endTime string, venueID, capacity int) (*ent.Event, error)
	GetAll(ctx context.Context) ([]*ent.Event, error)
	GetByID(ctx context.Context, id int) (*ent.Event, error)
	Update(ctx context.Context, id int, name, description string, date time.Time, start, end string, capacity, venueID int) (*ent.Event, error)
	Delete(ctx context.Context, id int) error
	List(ctx context.Context, name, status string, date *time.Time, page, limit int) ([]*ent.Event, error)
}

type eventService struct {
	repo      repository.EventRepository
	venueRepo repository.VenueRepository
}

func NewEventService(repo repository.EventRepository, venueRepo repository.VenueRepository) EventService {
	return &eventService{
		repo:      repo,
		venueRepo: venueRepo,
	}
}

func (s *eventService) Create(ctx context.Context, name, description string, eventDate time.Time, startTime, endTime string, venueID, capacity int) (*ent.Event, error) {
	if strings.TrimSpace(name) == "" {
		return nil, errors.New("event name is required")
	}
	if eventDate.Before(time.Now()) {
		return nil, errors.New("event date must be in the future")
	}
	if venueID <= 0 || capacity <= 0 {
		return nil, errors.New("valid venue and positive ticket capacity are required")
	}
	if startTime == "" || endTime == "" {
		return nil, errors.New("start time and end time are required")
	}

	venue, err := s.venueRepo.GetByID(ctx, venueID)
	if err != nil {
		return nil, errors.New("venue does not exist")
	}

	if capacity > venue.MaxCapacity {
		return nil, errors.New("event ticket capacity cannot exceed venue maximum capacity")
	}

	return s.repo.Create(ctx, name, description, eventDate, startTime, endTime, capacity, venueID)
}

func (s *eventService) GetAll(ctx context.Context) ([]*ent.Event, error) {
	return s.repo.GetAll(ctx)
}

func (s *eventService) GetByID(ctx context.Context, id int) (*ent.Event, error) {
	if id <= 0 {
		return nil, errors.New("invalid event ID")
	}
	return s.repo.GetByID(ctx, id)
}

func (s *eventService) Update(
	ctx context.Context,
	id int,
	name, description string,
	date time.Time,
	start, end string,
	capacity, venueID int,
) (*ent.Event, error) {

	if id <= 0 || strings.TrimSpace(name) == "" ||
		capacity <= 0 || venueID <= 0 ||
		strings.TrimSpace(start) == "" ||
		strings.TrimSpace(end) == "" {
		return nil, errors.New("all required event fields must be valid")
	}

	if !date.After(time.Now()) {
		return nil, errors.New("event date must be in the future")
	}

	// Check whether the event exists.
	_, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return nil, errors.New("event not found")
	}

	// Check whether the selected venue exists.
	venue, err := s.venueRepo.GetByID(ctx, venueID)
	if err != nil {
		return nil, errors.New("venue not found")
	}

	// Event capacity cannot exceed venue capacity.
	if capacity > venue.MaxCapacity {
		return nil, errors.New("event capacity cannot exceed venue capacity")
	}

	// Count tickets from confirmed bookings only.
	bookedTickets, err := s.repo.GetConfirmedTicketCount(ctx, id)
	if err != nil {
		return nil, err
	}

	// Capacity cannot be reduced below already-booked tickets.
	if capacity < bookedTickets {
		return nil, errors.New("capacity cannot be less than confirmed booked tickets")
	}

	available := capacity - bookedTickets

	return s.repo.Update(
		ctx, id, name, description,
		date, start, end, capacity, available, venueID,
	)
}

func (s *eventService) Delete(ctx context.Context, id int) error {
	if id <= 0 {
		return errors.New("invalid event ID")
	}
	return s.repo.Delete(ctx, id)
}

func (s *eventService) List(ctx context.Context, name, status string, date *time.Time, page, limit int) ([]*ent.Event, error) {
	if page <= 0 {
		page = 1
	}
	if limit <= 0 {
		limit = 10
	}
	if limit > 100 {
		limit = 100
	}
	if status != "" && status != "upcoming" && status != "completed" && status != "cancelled" {
		return nil, errors.New("invalid event status")
	}

	offset := (page - 1) * limit
	return s.repo.List(ctx, name, status, date, offset, limit)
}
func (s *eventService) GetUpcoming(ctx context.Context) ([]*ent.Event, error) {
	return s.repo.GetUpcoming(ctx)
}

func (s *eventService) GetAvailable(ctx context.Context) ([]*ent.Event, error) {
	return s.repo.GetAvailable(ctx)
}

func (s *eventService) GetFullyBooked(ctx context.Context) ([]*ent.Event, error) {
	return s.repo.GetFullyBooked(ctx)
}
