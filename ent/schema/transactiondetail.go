package schema

import (
	"entgo.io/ent"
	"entgo.io/ent/schema/edge"
	"entgo.io/ent/schema/field"
)

// TransactionDetail holds the schema definition for the TransactionDetail entity.
type TransactionDetail struct {
	ent.Schema
}

// Fields of the TransactionDetail.
func (TransactionDetail) Fields() []ent.Field {
	return []ent.Field{
		field.String("code"),
		field.Int("quantity"),
		field.Float("price"),
		field.Float("subtotal"),
	}
}

// Edges of the TransactionDetail.
func (TransactionDetail) Edges() []ent.Edge {
	return []ent.Edge{
		edge.From("transaction", Transaction.Type).
			Ref("details").
			Unique().
			Required(),
		// ✅ this must exactly match Ref("token") in Token.go
		edge.To("token", Token.Type).Unique(),
	}
}
