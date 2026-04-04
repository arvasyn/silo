package schema

import (
	"entgo.io/ent"
	"entgo.io/ent/schema"
	"entgo.io/ent/schema/edge"
	"entgo.io/ent/schema/field"
)

type Device struct {
	ent.Schema
}

func (Device) Fields() []ent.Field {
	return []ent.Field{
		field.String("id").
			StorageKey("serial_number").
			StructTag(`json:"serial_number"`).
			Unique().
			NotEmpty().
			Immutable(),
		field.Uint64("flags").
			Default(0).
			StructTag(`json:"flags"`),
		field.String("model").
			Immutable(),
		field.String("os").
			Optional(),
		field.Enum("management_mode").
			Values("personal", "supervised").
			Default("personal"),
		field.Time("last_seen_at").
			Optional().
			Nillable(),
	}
}

func (Device) Annotations() []schema.Annotation {
	return []schema.Annotation{
		edge.Annotation{
			StructTag: `json:"-"`,
		},
	}
}

func (Device) Edges() []ent.Edge {
	return []ent.Edge{
		edge.From("organization", Organization.Type).
			Ref("devices").
			Unique(),
		edge.From("owner", Account.Type).
			Ref("devices").
			Unique(),
		edge.To("sessions", Session.Type).
			Unique(),
	}
}
