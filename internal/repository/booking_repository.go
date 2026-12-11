package repository

import (
	"context"
	"errors"

	"event-management-system/ent"
	"event-management-system/ent/attendee"
	"event-management-system/ent/booking"
	"event-management-system/ent/event"
)

type BookingRepository interface {
	GetAll(ctx context.Context) ([]*ent.Booking, error)
	Create(ctx context.Context, attendeeID, eventID, tickets int) (*ent.Booking, error)
	GetByID(ctx context.Context, id int) (*ent.Booking, error)
	GetByAttendee(ctx context.Context, attendeeID int) ([]*ent.Booking, error)
	GetByEvent(ctx context.Context, eventID int) ([]*ent.Booking, error)
	UpdateStatus(ctx context.Context, id int, status string) error
}

type bookingRepository struct {
	client *ent.Client
}

func NewBookingRepository(client *ent.Client) BookingRepository {
	return &bookingRepository{client: client}
}

// Create reserves tickets and creates a booking in one transaction.
func (r *bookingRepository) Create(ctx context.Context, attendeeID, eventID, tickets int) (*ent.Booking, error) {
	if tickets <= 0 {
		return nil, errors.New("ticket quantity must be greater than zero")
	}

	tx, err := r.client.Tx(ctx)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback()

	// Atomically reduce available tickets only when enough remain.
	updated, err := tx.Event.Update().
		Where(
			event.ID(eventID),
			event.AvailableTicketsGTE(tickets),
		).
		AddAvailableTickets(-tickets).
		Save(ctx)
	if err != nil {
		return nil, err
	}

	if updated == 0 {
		return nil, errors.New("event not found or insufficient tickets available")
	}

	// Create the booking inside the same transaction.
	newBooking, err := tx.Booking.Create().
		SetNumberOfTickets(tickets).
		SetStatus("confirmed").
		SetAttendeeID(attendeeID).
		SetEventID(eventID).
		Save(ctx)
	if err != nil {
		return nil, err
	}

	if err := tx.Commit(); err != nil {
		return nil, err
	}

	return newBooking, nil
}

func (r *bookingRepository) GetByID(ctx context.Context, id int) (*ent.Booking, error) {
	return r.client.Booking.Query().
		Where(booking.ID(id)).
		WithEvent().
		WithAttendee().
		Only(ctx)
}

func (r *bookingRepository) GetByAttendee(ctx context.Context, attendeeID int) ([]*ent.Booking, error) {
	return r.client.Booking.Query().
		Where(booking.HasAttendeeWith(attendee.ID(attendeeID))).
		WithEvent().
		All(ctx)
}

func (r *bookingRepository) GetByEvent(ctx context.Context, eventID int) ([]*ent.Booking, error) {
	return r.client.Booking.Query().
		Where(booking.HasEventWith(event.ID(eventID))).
		WithAttendee().
		All(ctx)
}

// UpdateStatus handles cancellation and restores reserved tickets.
func (r *bookingRepository) UpdateStatus(ctx context.Context, id int, status string) error {
	if status != "cancelled" {
		return errors.New("invalid booking status")
	}

	tx, err := r.client.Tx(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback()

	existingBooking, err := tx.Booking.Query().
		Where(booking.ID(id)).
		WithEvent().
		Only(ctx)
	if err != nil {
		return err
	}

	if existingBooking.Status != "confirmed" {
		return errors.New("booking is already cancelled or cannot be cancelled")
	}

	updated, err := tx.Booking.Update().
		Where(
			booking.ID(id),
			booking.StatusEQ("confirmed"),
		).
		SetStatus("cancelled").
		Save(ctx)
	if err != nil {
		return err
	}

	if updated == 0 {
		return errors.New("booking is already cancelled or cannot be cancelled")
	}

	err = tx.Event.UpdateOneID(existingBooking.Edges.Event.ID).
		AddAvailableTickets(existingBooking.NumberOfTickets).
		Exec(ctx)
	if err != nil {
		return err
	}

	return tx.Commit()
}
func (r *bookingRepository) GetAll(ctx context.Context) ([]*ent.Booking, error) {
	return r.client.Booking.Query().
		WithAttendee().
		WithEvent().
		All(ctx)
}
