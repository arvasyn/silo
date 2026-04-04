package schema

import (
	"context"

	"entgo.io/ent"
	"entgo.io/ent/schema"
	"entgo.io/ent/schema/edge"
	"entgo.io/ent/schema/field"
	"github.com/arvasyn/silo/api/model"
	gen "github.com/arvasyn/silo/internal/ent"
	"github.com/arvasyn/silo/internal/ent/hook"
	"github.com/arvasyn/silo/internal/services/knox"
	"github.com/google/uuid"
)

type Profile struct {
	ent.Schema
}

func (Profile) Fields() []ent.Field {
	return []ent.Field{
		field.UUID("id", uuid.UUID{}).
			Default(func() uuid.UUID {
				return uuid.Must(uuid.NewV7())
			}).
			Immutable().
			StructTag(`json:"-"`),

		field.JSON("name", model.Name{}).
			StructTag(`json:"name"`),
		field.String("date_of_birth").
			StructTag(`json:"date_of_birth"`),
		field.String("avatar").Optional().
			StructTag(`json:"avatar"`),
	}
}

func (Profile) Annotations() []schema.Annotation {
	return []schema.Annotation{
		edge.Annotation{
			StructTag: `json:"-"`,
		},
	}
}

func (Profile) Edges() []ent.Edge {
	return []ent.Edge{
		edge.From("account", Account.Type).
			Ref("profile").
			Unique().
			Required(),
	}
}

func (Profile) Hooks() []ent.Hook {
	return []ent.Hook{
		hook.On(
			func(next ent.Mutator) ent.Mutator {
				return hook.ProfileFunc(func(ctx context.Context, m *gen.ProfileMutation) (ent.Value, error) {

					if dob, ok := m.DateOfBirth(); ok {
						value, err := knox.Encrypt(dob)
						if err != nil {
							return nil, err
						}
						m.SetDateOfBirth(value)
					}

					return next.Mutate(ctx, m)
				})
			},
			ent.OpCreate|ent.OpUpdate|ent.OpUpdateOne,
		),
	}
}

func (Profile) Interceptors() []ent.Interceptor {
	return []ent.Interceptor{
		ent.InterceptFunc(func(next ent.Querier) ent.Querier {
			return ent.QuerierFunc(func(ctx context.Context, q ent.Query) (ent.Value, error) {
				value, err := next.Query(ctx, q)
				if err != nil {
					return nil, err
				}

				if profiles, ok := value.([]*gen.Profile); ok {
					for _, p := range profiles {
						dob, err := knox.Decrypt(p.DateOfBirth)
						if err != nil {
							return nil, err
						}
						p.DateOfBirth = dob
					}
				}
				return value, nil
			})
		}),
	}
}
