package schema

import (
	"entgo.io/ent"
	"entgo.io/ent/schema"
	"entgo.io/ent/schema/edge"
	"entgo.io/ent/schema/field"
	"github.com/google/uuid"
)

type Organization struct {
	ent.Schema
}

func (Organization) Fields() []ent.Field {
	return []ent.Field{
		field.UUID("id", uuid.UUID{}).
			Default(func() uuid.UUID {
				return uuid.Must(uuid.NewV7())
			}).
			Immutable(),

		field.String("name").
			NotEmpty(),
		field.String("description").
			Optional(),

		field.Uint64("flags"),
		field.JSON("administrators", []uuid.UUID{}),

		field.String("slug").
			Unique(),
		field.Enum("type").
			Values("personal", "enterprise").
			Default("personal"),
	}
}

func (Organization) Annotations() []schema.Annotation {
	return []schema.Annotation{
		edge.Annotation{
			StructTag: `json:"with"`,
		},
	}
}

func (Organization) Edges() []ent.Edge {
	return []ent.Edge{
		edge.To("members", Account.Type),
		edge.To("devices", Device.Type),
	}
}
