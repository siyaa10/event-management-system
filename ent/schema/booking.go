package schema

import (
	"fmt"
	"time"

	"entgo.io/ent"
	"entgo.io/ent/schema/edge"
	"entgo.io/ent/schema/field"
)

type Booking struct {
	ent.Schema
}

func (Booking) Fields() []ent.Field {
	return []ent.Field{
		field.Int("number_of_tickets").Positive(),
		field.Time("booking_date").Default(time.Now),
		field.String("status").Default("confirmed").Validate(func(s string) error {
			if s != "confirmed" && s != "cancelled" {
				return fmt.Errorf("status must be confirmed or cancelled")
			}
			return nil
		}),
	}
}

func (Booking) Edges() []ent.Edge {
	return []ent.Edge{
		edge.From("attendee", Attendee.Type).
			Ref("bookings").
			Unique().
			Required(),
		edge.From("event", Event.Type).
			Ref("bookings").
			Unique().
			Required(),
	}
}
