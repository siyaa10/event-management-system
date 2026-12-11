package repository

import (
	"context"

	"event-management-system/ent"
	"event-management-system/ent/event"
	"event-management-system/ent/venue"
)

type VenueRepository interface {
	GetEvents(ctx context.Context, venueID int) ([]*ent.Event, error)
	Create(ctx context.Context, name, address string, capacity int) (*ent.Venue, error)
	GetAll(ctx context.Context) ([]*ent.Venue, error)
	GetByID(ctx context.Context, id int) (*ent.Venue, error)
	Update(ctx context.Context, id int, name, address string, capacity int) (*ent.Venue, error)
	Delete(ctx context.Context, id int) error
}

type venueRepository struct {
	client *ent.Client
}

func NewVenueRepository(client *ent.Client) VenueRepository {
	return &venueRepository{client: client}
}

func (r *venueRepository) Create(ctx context.Context, name, address string, capacity int) (*ent.Venue, error) {
	return r.client.Venue.Create().
		SetName(name).
		SetAddress(address).
		SetMaxCapacity(capacity).
		Save(ctx)
}

func (r *venueRepository) GetAll(ctx context.Context) ([]*ent.Venue, error) {
	return r.client.Venue.Query().All(ctx)
}

func (r *venueRepository) GetByID(ctx context.Context, id int) (*ent.Venue, error) {
	return r.client.Venue.Get(ctx, id)
}

func (r *venueRepository) Update(ctx context.Context, id int, name, address string, capacity int) (*ent.Venue, error) {
	return r.client.Venue.UpdateOneID(id).
		SetName(name).
		SetAddress(address).
		SetMaxCapacity(capacity).
		Save(ctx)
}

func (r *venueRepository) Delete(ctx context.Context, id int) error {
	return r.client.Venue.DeleteOneID(id).Exec(ctx)
}
func (r *venueRepository) GetEvents(ctx context.Context, venueID int) ([]*ent.Event, error) {
	return r.client.Event.Query().
		Where(event.HasVenueWith(venue.ID(venueID))).
		All(ctx)
}
