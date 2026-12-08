package feature_test

import (
	"testing"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/database/factories"
	"app/models"
	"app/services"
	"app/tests"
)

func TestExpireClosesFinishedWindowsOnly(t *testing.T) {
	client := tests.New(t)
	client.Seed("plans")

	user := client.Create(factories.User)
	plan := findPlan(t, client, "starter-10")
	ctx := client.Context()

	now := time.Now().UTC()
	past := now.Add(-time.Hour)
	future := now.Add(24 * time.Hour)

	finished := models.Subscription{
		UserID: user.ID, PlanID: plan.ID, Status: models.SubscriptionActive,
		Source: models.SourceTrial, StartsAt: past.Add(-72 * time.Hour), EndsAt: &past,
	}
	live := models.Subscription{
		UserID: user.ID, PlanID: plan.ID, Status: models.SubscriptionActive,
		Source: models.SourceTrial, StartsAt: now, EndsAt: &future,
	}
	if err := model.Create(ctx, &finished); err != nil {
		t.Fatalf("finished: %v", err)
	}
	if err := model.Create(ctx, &live); err != nil {
		t.Fatalf("live: %v", err)
	}

	changed, err := services.From(ctx).ExpireSubscriptions(ctx, now)
	if err != nil {
		t.Fatalf("expire: %v", err)
	}
	if changed != 1 {
		t.Fatalf("expected 1 expired row, got %d", changed)
	}

	client.AssertDatabaseHas("subscriptions", map[string]any{
		"id":     finished.ID,
		"status": models.SubscriptionExpired,
	})
	client.AssertDatabaseHas("subscriptions", map[string]any{
		"id":     live.ID,
		"status": models.SubscriptionActive,
	})
}

func TestExpireVoidsStaleLicenseKeys(t *testing.T) {
	client := tests.New(t)
	client.Seed("plans")

	reseller := client.Create(factories.User, func(u *models.User) {
		u.Role = models.RoleReseller
	})
	plan := findPlan(t, client, "starter-10")
	ctx := client.Context()

	now := time.Now().UTC()
	past := now.Add(-time.Minute)

	stale := models.LicenseKey{
		ResellerID: reseller.ID, PlanID: plan.ID, Key: "AAAA-BBBB-CCCC-DDDD",
		DurationDays: 10, Status: models.LicenseUnused, ExpiresAt: &past,
	}
	open := models.LicenseKey{
		ResellerID: reseller.ID, PlanID: plan.ID, Key: "EEEE-FFFF-GGGG-HHHH",
		DurationDays: 10, Status: models.LicenseUnused,
	}
	if err := model.Create(ctx, &stale); err != nil {
		t.Fatalf("stale: %v", err)
	}
	if err := model.Create(ctx, &open); err != nil {
		t.Fatalf("open: %v", err)
	}

	changed, err := services.From(ctx).ExpireLicenseKeys(ctx, now)
	if err != nil {
		t.Fatalf("expire keys: %v", err)
	}
	if changed != 1 {
		t.Fatalf("expected 1 revoked key, got %d", changed)
	}

	client.AssertDatabaseHas("license_keys", map[string]any{
		"id":     stale.ID,
		"status": models.LicenseRevoked,
	})
	client.AssertDatabaseHas("license_keys", map[string]any{
		"id":     open.ID,
		"status": models.LicenseUnused,
	})
}

func TestPruneDropsOnlyJobsPastTheCutoff(t *testing.T) {
	client := tests.New(t)

	user := client.Create(factories.User)
	ctx := client.Context()
	now := time.Now().UTC()

	old := models.EncodeJob{
		UserID: user.ID, Name: "old", Profile: "standard",
		Status: models.JobDone, BytesIn: 10, BytesOut: 20,
	}
	fresh := models.EncodeJob{
		UserID: user.ID, Name: "fresh", Profile: "standard",
		Status: models.JobDone, BytesIn: 10, BytesOut: 20,
	}
	if err := model.Create(ctx, &old); err != nil {
		t.Fatalf("old: %v", err)
	}
	if err := model.Create(ctx, &fresh); err != nil {
		t.Fatalf("fresh: %v", err)
	}

	if _, err := model.Query[models.EncodeJob]().
		WhereEq("id", old.ID).
		Update(ctx, db.Values{"created_at": now.AddDate(0, 0, -90)}); err != nil {
		t.Fatalf("backdate: %v", err)
	}

	cutoff := now.AddDate(0, 0, -30)

	count, err := services.From(ctx).CountJobsBefore(ctx, cutoff)
	if err != nil {
		t.Fatalf("count: %v", err)
	}
	if count != 1 {
		t.Fatalf("expected 1 job past the cutoff, got %d", count)
	}

	deleted, err := services.From(ctx).PruneJobs(ctx, cutoff)
	if err != nil {
		t.Fatalf("prune: %v", err)
	}
	if deleted != 1 {
		t.Fatalf("expected 1 deleted job, got %d", deleted)
	}

	client.AssertDatabaseHas("encode_jobs", map[string]any{"id": fresh.ID})
	if _, err := model.Find[models.EncodeJob](ctx, old.ID); !db.IsNotFound(err) {
		t.Fatalf("expected the old job to be gone, got %v", err)
	}
}
