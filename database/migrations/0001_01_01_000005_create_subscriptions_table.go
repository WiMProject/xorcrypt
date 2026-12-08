package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createSubscriptionsTable(ctx context.Context) error {
	return schema.Create(ctx, "subscriptions", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("user_id").Constrained().CascadeOnDelete()
		table.ForeignID("plan_id").Constrained()
		table.String("status").Default("active")
		table.String("source").Default("purchase")
		table.Timestamp("starts_at")
		table.Timestamp("ends_at").Nullable()
		table.Timestamps()

		table.Index("user_id", "status")
	})
}
