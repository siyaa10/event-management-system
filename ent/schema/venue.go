package schema

import (
	"entgo.io/ent"
	"entgo.io/ent/schema/edge"
	"entgo.io/ent/schema/field"
)

type Venue struct {
	ent.Schema
}

func (Venue) Fields() []ent.Field {
	return []ent.Field{
		field.String("name").NotEmpty(),
		field.String("address").NotEmpty(),
		field.Int("max_capacity").Positive(),
	}
}

func (Venue) Edges() []ent.Edge {
	return []ent.Edge{
		edge.To("events", Event.Type),
	}
}
