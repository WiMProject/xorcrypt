package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createResellerCreditsTable(ctx context.Context) error {
	return schema.Create(ctx, "reseller_credits", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("user_id").Constrained().CascadeOnDelete()
		table.Integer("balance").Default(0)
		table.Timestamps()

		table.Unique("user_id")
	})
}
