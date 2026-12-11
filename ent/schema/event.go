package schema

import (
	"fmt"

	"entgo.io/ent"
	"entgo.io/ent/schema/edge"
	"entgo.io/ent/schema/field"
)

type Event struct {
	ent.Schema
}

func (Event) Fields() []ent.Field {
	return []ent.Field{
		field.String("name").NotEmpty(),
		field.String("description").Optional(),
		field.Time("event_date"),
		field.String("start_time").NotEmpty(),
		field.String("end_time").NotEmpty(),
		field.Int("total_capacity").Positive(),
		field.Int("available_tickets").Min(0),
		field.String("status").Default("upcoming").Validate(func(s string) error {
			if s != "upcoming" && s != "completed" && s != "cancelled" {
				return fmt.Errorf("invalid event status")
			}
			return nil
		}),
	}
}

func (Event) Edges() []ent.Edge {
	return []ent.Edge{
		edge.From("venue", Venue.Type).
			Ref("events").
			Unique().
			Required(),
		edge.To("bookings", Booking.Type),
	}
}
