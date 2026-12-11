package repository

import (
	"context"

	"event-management-system/ent"
)

type AttendeeRepository interface {
	Create(ctx context.Context, name, email, phone string) (*ent.Attendee, error)
	GetAll(ctx context.Context) ([]*ent.Attendee, error)
	GetByID(ctx context.Context, id int) (*ent.Attendee, error)
	Update(ctx context.Context, id int, name, email, phone string) (*ent.Attendee, error)
}

type attendeeRepository struct {
	client *ent.Client
}

func NewAttendeeRepository(client *ent.Client) AttendeeRepository {
	return &attendeeRepository{client: client}
}

func (r *attendeeRepository) Create(ctx context.Context, name, email, phone string) (*ent.Attendee, error) {
	return r.client.Attendee.Create().
		SetName(name).
		SetEmail(email).
		SetPhoneNumber(phone).
		Save(ctx)
}

func (r *attendeeRepository) GetAll(ctx context.Context) ([]*ent.Attendee, error) {
	return r.client.Attendee.Query().All(ctx)
}

func (r *attendeeRepository) GetByID(ctx context.Context, id int) (*ent.Attendee, error) {
	return r.client.Attendee.Get(ctx, id)
}

func (r *attendeeRepository) Update(ctx context.Context, id int, name, email, phone string) (*ent.Attendee, error) {
	return r.client.Attendee.UpdateOneID(id).
		SetName(name).
		SetEmail(email).
		SetPhoneNumber(phone).
		Save(ctx)
}
