package schema

import (
	"entgo.io/ent"
	"entgo.io/ent/schema"
	"entgo.io/ent/schema/edge"
	"entgo.io/ent/schema/field"
	"github.com/arvasyn/silo/api/model"
	"github.com/google/uuid"
)

type Account struct {
	ent.Schema
}

func (Account) Fields() []ent.Field {
	return []ent.Field{
		field.UUID("id", uuid.UUID{}).
			Default(func() uuid.UUID {
				return uuid.Must(uuid.NewV7())
			}).
			Immutable(),

		field.Uint64("flags").
			Default(0).
			StructTag(`json:"flags"`),
		field.JSON("actions_required", []model.ActionRequiredResponse{}).
			Default([]model.ActionRequiredResponse{}),

		field.String("email"),
		field.String("email_hash").
			Unique().
			Sensitive(),
		field.String("password_hash").
			Sensitive(),

		field.Bool("mfa_enabled").
			Default(false).
			StructTag(`json:"mfa_enabled"`),
		field.String("mfa_secret").
			Optional().
			Sensitive(),
		field.String("mfa_backup_codes").
			Optional().
			Sensitive(),
		field.Int("failed_attempts").
			Default(0),

		field.Time("scheduled_deletion_at").
			Optional().
			Nillable(),
	}
}

func (Account) Annotations() []schema.Annotation {
	return []schema.Annotation{
		edge.Annotation{
			StructTag: `json:"with"`,
		},
	}
}

func (Account) Edges() []ent.Edge {
	return []ent.Edge{
		edge.From("organization", Organization.Type).
			Ref("members").Unique(),
		edge.To("profile", Profile.Type).
			Unique(),
		edge.To("sessions", Session.Type),
		edge.To("devices", Device.Type),
	}
}
