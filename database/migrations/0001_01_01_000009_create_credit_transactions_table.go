package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createCreditTransactionsTable(ctx context.Context) error {
	return schema.Create(ctx, "credit_transactions", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("user_id").Constrained().CascadeOnDelete()
		table.Integer("amount")
		table.Integer("balance_after").Default(0)
		table.String("reason")
		table.String("reference").Nullable()
		table.Timestamps()

		table.Index("user_id", "created_at")
	})
}
