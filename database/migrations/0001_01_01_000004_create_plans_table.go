package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createPlansTable(ctx context.Context) error {
	return schema.Create(ctx, "plans", func(table *schema.Blueprint) {
		table.ID()
		table.String("name")
		table.String("slug").Unique()
		table.Text("description").Nullable()
		table.Integer("price_cents").Default(0)
		table.String("currency").Default("USD")
		table.Integer("duration_days")
		table.BigInteger("max_bytes").Default(0)
		table.String("profile").Default("standard")
		table.Boolean("is_trial").Default(false)
		table.Boolean("is_active").Default(true)
		table.Integer("sort_order").Default(0)
		table.Timestamps()
	})
}
