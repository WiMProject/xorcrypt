package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createAPIKeysTable(ctx context.Context) error {
	return schema.Create(ctx, "api_keys", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("user_id").Constrained().CascadeOnDelete()
		table.String("name")
		table.String("prefix").Length(16).Index()
		table.String("hash").Unique()
		table.Timestamp("last_used_at").Nullable()
		table.Timestamp("expires_at").Nullable()
		table.Timestamp("revoked_at").Nullable()
		table.Timestamps()
	})
}
