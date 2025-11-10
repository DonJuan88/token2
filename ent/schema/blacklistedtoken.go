package schema

import (
	"time"

	"entgo.io/ent"
	"entgo.io/ent/schema/field"
)

// BlacklistedToken holds the schema definition for the BlacklistedToken entity.
type BlacklistedToken struct {
	ent.Schema
}

// Fields of the BlacklistedToken.
func (BlacklistedToken) Fields() []ent.Field {
	return []ent.Field{
		field.String("token").NotEmpty().Unique(),
		field.Time("expired_at").Default(time.Now),
	}
}

// Edges of the BlacklistedToken.
func (BlacklistedToken) Edges() []ent.Edge {
	return nil
}
