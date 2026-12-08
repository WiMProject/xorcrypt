package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func addWorkspacePrefsToUsersTable(ctx context.Context) error {
	return schema.Alter(ctx, "users", func(table *schema.Blueprint) {
		table.String("headline").Default("")
		table.String("default_profile").Default("standard")
		table.Integer("default_layers").Default(6)
		table.String("default_watermark").Default("")
		table.String("default_bind").Default("")
		table.Boolean("reduce_motion").Default(false)
	})
}
