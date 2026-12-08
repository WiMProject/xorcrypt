package services

import (
	"context"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/models"
)

// ExpireSubscriptions closes every active window whose end has passed and
// returns how many rows changed. It is safe to run repeatedly.
func (s *Services) ExpireSubscriptions(ctx context.Context, now time.Time) (int64, error) {
	now = now.UTC()

	return model.Query[models.Subscription]().
		WhereEq("status", models.SubscriptionActive).
		WhereNotNull("ends_at").
		WhereLt("ends_at", now).
		Update(ctx, db.Values{"status": models.SubscriptionExpired, "updated_at": now})
}

// ExpireLicenseKeys voids unused keys whose own expiry has passed.
func (s *Services) ExpireLicenseKeys(ctx context.Context, now time.Time) (int64, error) {
	now = now.UTC()

	return model.Query[models.LicenseKey]().
		WhereEq("status", models.LicenseUnused).
		WhereNotNull("expires_at").
		WhereLt("expires_at", now).
		Update(ctx, db.Values{"status": models.LicenseRevoked, "updated_at": now})
}

// PruneJobs deletes encode jobs created before the cutoff and returns how many
// rows went away. Output blobs are the bulk of the table, so this is the only
// reclaim path.
func (s *Services) PruneJobs(ctx context.Context, before time.Time) (int64, error) {
	return model.Query[models.EncodeJob]().
		WhereLt("created_at", before.UTC()).
		Delete(ctx)
}

// CountJobsBefore reports how many jobs a prune at the cutoff would remove.
func (s *Services) CountJobsBefore(ctx context.Context, before time.Time) (int, error) {
	return model.Query[models.EncodeJob]().
		WhereLt("created_at", before.UTC()).
		Count(ctx)
}
