package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createLicenseKeysTable(ctx context.Context) error {
	return schema.Create(ctx, "license_keys", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("reseller_id").References("users").CascadeOnDelete()
		table.ForeignID("plan_id").Constrained()
		table.String("key").Unique()
		table.Integer("duration_days")
		table.String("status").Default("unused")
		table.ForeignID("redeemed_by").Nullable().References("users").NullOnDelete()
		table.Timestamp("redeemed_at").Nullable()
		table.Timestamp("expires_at").Nullable()
		table.Timestamps()

		table.Index("reseller_id", "status")
	})
}
