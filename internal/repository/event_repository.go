package repository

import (
	"context"
	"time"

	"event-management-system/ent"
	"event-management-system/ent/booking"
	"event-management-system/ent/event"
	"event-management-system/ent/predicate"
)

type EventRepository interface {
	GetUpcoming(ctx context.Context) ([]*ent.Event, error)
	GetAvailable(ctx context.Context) ([]*ent.Event, error)
	GetFullyBooked(ctx context.Context) ([]*ent.Event, error)
	Create(ctx context.Context, name, description string, date time.Time, start, end string, capacity, venueID int) (*ent.Event, error)
	GetAll(ctx context.Context) ([]*ent.Event, error)
	GetByID(ctx context.Context, id int) (*ent.Event, error)
	Update(ctx context.Context, id int, name, description string, date time.Time, start, end string, capacity, available, venueID int) (*ent.Event, error)
	Delete(ctx context.Context, id int) error
	List(ctx context.Context, name, status string, date *time.Time, offset, limit int) ([]*ent.Event, error)
	GetConfirmedTicketCount(ctx context.Context, eventID int) (int, error)
}

type eventRepository struct {
	client *ent.Client
}

func NewEventRepository(client *ent.Client) EventRepository {
	return &eventRepository{client: client}
}

func (r *eventRepository) Create(ctx context.Context, name, description string, date time.Time, start, end string, capacity, venueID int) (*ent.Event, error) {
	return r.client.Event.Create().
		SetName(name).
		SetDescription(description).
		SetEventDate(date).
		SetStartTime(start).
		SetEndTime(end).
		SetTotalCapacity(capacity).
		SetAvailableTickets(capacity).
		SetStatus("upcoming").
		SetVenueID(venueID).
		Save(ctx)
}

func (r *eventRepository) GetAll(ctx context.Context) ([]*ent.Event, error) {
	return r.client.Event.Query().WithVenue().All(ctx)
}

func (r *eventRepository) GetByID(ctx context.Context, id int) (*ent.Event, error) {
	return r.client.Event.Query().
		Where(event.ID(id)).
		WithVenue().
		Only(ctx)
}

func (r *eventRepository) Update(
	ctx context.Context,
	id int,
	name, description string,
	date time.Time,
	start, end string,
	capacity, available, venueID int,
) (*ent.Event, error) {
	return r.client.Event.UpdateOneID(id).
		SetName(name).
		SetDescription(description).
		SetEventDate(date).
		SetStartTime(start).
		SetEndTime(end).
		SetTotalCapacity(capacity).
		SetAvailableTickets(available).
		SetVenueID(venueID).
		Save(ctx)
}

func (r *eventRepository) Delete(ctx context.Context, id int) error {
	return r.client.Event.DeleteOneID(id).Exec(ctx)
}

// List searches, filters and paginates events.
func (r *eventRepository) List(ctx context.Context, name, status string, date *time.Time, offset, limit int) ([]*ent.Event, error) {
	var predicates []predicate.Event

	if name != "" {
		predicates = append(predicates, event.NameContainsFold(name))
	}

	if status != "" {
		predicates = append(predicates, event.StatusEQ(status))
	}

	if date != nil {
		nextDay := date.AddDate(0, 0, 1)
		predicates = append(predicates,
			event.EventDateGTE(*date),
			event.EventDateLT(nextDay),
		)
	}

	query := r.client.Event.Query().
		Where(predicates...).
		WithVenue().
		Order(ent.Asc(event.FieldEventDate)).
		Offset(offset).
		Limit(limit)

	return query.All(ctx)
}

func (r *eventRepository) GetUpcoming(ctx context.Context) ([]*ent.Event, error) {
	return r.client.Event.Query().
		Where(
			event.StatusEQ("upcoming"),
			event.EventDateGTE(time.Now()),
		).
		WithVenue().
		All(ctx)
}

func (r *eventRepository) GetAvailable(ctx context.Context) ([]*ent.Event, error) {
	return r.client.Event.Query().
		Where(event.AvailableTicketsGT(0)).
		WithVenue().
		All(ctx)
}

func (r *eventRepository) GetFullyBooked(ctx context.Context) ([]*ent.Event, error) {
	return r.client.Event.Query().
		Where(event.AvailableTicketsEQ(0)).
		WithVenue().
		All(ctx)
}
func (r *eventRepository) GetConfirmedTicketCount(ctx context.Context, eventID int) (int, error) {
	bookings, err := r.client.Booking.Query().
		Where(
			booking.HasEventWith(event.ID(eventID)),
			booking.StatusEQ("confirmed"),
		).
		All(ctx)

	if err != nil {
		return 0, err
	}

	total := 0
	for _, b := range bookings {
		total += b.NumberOfTickets
	}

	return total, nil
}
