package schema

import (
	"time"

	"entgo.io/ent"
	"entgo.io/ent/schema/edge"
	"entgo.io/ent/schema/field"
)

// Token holds the schema definition for the Token entity.
type Token struct {
	ent.Schema
}

// Fields of the Token.
func (Token) Fields() []ent.Field {
	return []ent.Field{
		field.String("token").NotEmpty().Unique(),
		field.String("status").Default("active"),
		field.Time("registered").Default(time.Now),
		field.Time("expires_at").Optional(),
		field.Int("device_qty").Default(0),
	}
}

// Edges of the Token.
func (Token) Edges() []ent.Edge {
	return []ent.Edge{
		// ✅ must exactly match "token" edge name above
		edge.From("transaction_detail", TransactionDetail.Type).
			Ref("token").
			Unique().
			Required(),
		edge.To("devices", Device.Type),
	}
}
