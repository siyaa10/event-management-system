package service

import (
	"context"
	"errors"

	"event-management-system/ent"
	"event-management-system/internal/repository"
)

type EventTicketTotal struct {
	EventID      int    `json:"event_id"`
	EventName    string `json:"event_name"`
	TotalTickets int    `json:"total_tickets"`
}

type AttendeeTicketTotal struct {
	AttendeeID   int    `json:"attendee_id"`
	AttendeeName string `json:"attendee_name"`
	TotalTickets int    `json:"total_tickets"`
}

type BookingService interface {
	GetTotalTicketsPerEvent(ctx context.Context) ([]EventTicketTotal, error)
	GetAttendeesWithMaxTickets(ctx context.Context) ([]AttendeeTicketTotal, error)
	Create(ctx context.Context, attendeeID, eventID, tickets int) (*ent.Booking, error)
	GetByID(ctx context.Context, id int) (*ent.Booking, error)
	GetByAttendee(ctx context.Context, attendeeID int) ([]*ent.Booking, error)
	GetByEvent(ctx context.Context, eventID int) ([]*ent.Booking, error)
	Cancel(ctx context.Context, id int) error
}

type bookingService struct {
	repo repository.BookingRepository
}

func NewBookingService(repo repository.BookingRepository) BookingService {
	return &bookingService{repo: repo}
}

func (s *bookingService) Create(ctx context.Context, attendeeID, eventID, tickets int) (*ent.Booking, error) {
	if attendeeID <= 0 || eventID <= 0 {
		return nil, errors.New("valid attendee ID and event ID are required")
	}
	if tickets <= 0 {
		return nil, errors.New("ticket quantity must be greater than zero")
	}

	return s.repo.Create(ctx, attendeeID, eventID, tickets)
}

func (s *bookingService) GetByID(ctx context.Context, id int) (*ent.Booking, error) {
	if id <= 0 {
		return nil, errors.New("invalid booking ID")
	}
	return s.repo.GetByID(ctx, id)
}

func (s *bookingService) GetByAttendee(ctx context.Context, attendeeID int) ([]*ent.Booking, error) {
	if attendeeID <= 0 {
		return nil, errors.New("invalid attendee ID")
	}
	return s.repo.GetByAttendee(ctx, attendeeID)
}

func (s *bookingService) GetByEvent(ctx context.Context, eventID int) ([]*ent.Booking, error) {
	if eventID <= 0 {
		return nil, errors.New("invalid event ID")
	}
	return s.repo.GetByEvent(ctx, eventID)
}

func (s *bookingService) Cancel(ctx context.Context, id int) error {
	if id <= 0 {
		return errors.New("invalid booking ID")
	}
	return s.repo.UpdateStatus(ctx, id, "cancelled")
}
func (s *bookingService) GetTotalTicketsPerEvent(ctx context.Context) ([]EventTicketTotal, error) {
	bookings, err := s.repo.GetAll(ctx)
	if err != nil {
		return nil, err
	}

	totals := make(map[int]*EventTicketTotal)

	for _, b := range bookings {
		if b.Status != "confirmed" {
			continue
		}
		event := b.Edges.Event

		if totals[event.ID] == nil {
			totals[event.ID] = &EventTicketTotal{
				EventID:   event.ID,
				EventName: event.Name,
			}
		}

		totals[event.ID].TotalTickets += b.NumberOfTickets
	}

	result := []EventTicketTotal{}
	for _, total := range totals {
		result = append(result, *total)
	}

	return result, nil
}

func (s *bookingService) GetAttendeesWithMaxTickets(ctx context.Context) ([]AttendeeTicketTotal, error) {
	bookings, err := s.repo.GetAll(ctx)
	if err != nil {
		return nil, err
	}

	totals := make(map[int]*AttendeeTicketTotal)

	for _, b := range bookings {
		if b.Status != "confirmed" {
			continue
		}
		attendee := b.Edges.Attendee

		if totals[attendee.ID] == nil {
			totals[attendee.ID] = &AttendeeTicketTotal{
				AttendeeID:   attendee.ID,
				AttendeeName: attendee.Name,
			}
		}

		totals[attendee.ID].TotalTickets += b.NumberOfTickets
	}

	var maxTickets int
	for _, total := range totals {
		if total.TotalTickets > maxTickets {
			maxTickets = total.TotalTickets
		}
	}

	result := []AttendeeTicketTotal{}
	for _, total := range totals {
		if total.TotalTickets == maxTickets {
			result = append(result, *total)
		}
	}

	return result, nil
}
