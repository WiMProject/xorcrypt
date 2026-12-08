package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createEncodeJobsTable(ctx context.Context) error {
	return schema.Create(ctx, "encode_jobs", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("user_id").Constrained().CascadeOnDelete()
		table.String("name")
		table.String("profile").Default("standard")
		table.String("status").Default("done")
		table.Text("error").Nullable()
		table.BigInteger("bytes_in").Default(0)
		table.BigInteger("bytes_out").Default(0)
		table.Text("stats").Nullable()
		table.LongText("output").Nullable()
		table.Timestamps()

		table.Index("user_id", "created_at")
	})
}
