package feature_test

import (
	"strconv"
	"testing"

	"app/database/factories"
	"app/models"
	"app/tests"
)

func TestAdminOverviewCountsThePlatform(t *testing.T) {
	client := tests.New(t)
	client.Seed("plans")

	admin := client.Create(factories.User, func(u *models.User) {
		u.Role = models.RoleAdmin
	})

	client.WithToken(issueToken(t, client, &admin)).
		GetJSON("/api/admin").
		AssertOK().
		AssertJSONPath("users", 1).
		AssertJSONPath("jobs", 0)
}

func TestAdminChangesRoles(t *testing.T) {
	client := tests.New(t)

	admin := client.Create(factories.User, func(u *models.User) {
		u.Role = models.RoleAdmin
	})
	target := client.Create(factories.User)

	client.WithToken(issueToken(t, client, &admin)).
		PatchJSON("/api/admin/users/"+strconv.FormatInt(target.ID, 10)+"/role", map[string]any{
			"role": models.RoleReseller,
		}).
		AssertOK().
		AssertJSONPath("role", models.RoleReseller)

	client.AssertDatabaseHas("users", map[string]any{
		"id":   target.ID,
		"role": models.RoleReseller,
	})
}

func TestAdminRejectsAnUnknownRole(t *testing.T) {
	client := tests.New(t)

	admin := client.Create(factories.User, func(u *models.User) {
		u.Role = models.RoleAdmin
	})
	target := client.Create(factories.User)

	client.WithToken(issueToken(t, client, &admin)).
		PatchJSON("/api/admin/users/"+strconv.FormatInt(target.ID, 10)+"/role", map[string]any{
			"role": "owner",
		}).
		AssertStatus(422)
}

func TestAdminGrantsASubscriptionWithoutPayment(t *testing.T) {
	client := tests.New(t)
	client.Seed("plans")

	admin := client.Create(factories.User, func(u *models.User) {
		u.Role = models.RoleAdmin
	})
	buyer := client.Create(factories.User)
	plan := findPlan(t, client, "pro-20")

	client.WithToken(issueToken(t, client, &admin)).
		PostJSON("/api/admin/subscriptions", map[string]any{
			"user_id": buyer.ID,
			"plan_id": plan.ID,
		}).
		AssertCreated().
		AssertJSONPath("source", models.SourceAdmin)

	client.AssertDatabaseHas("subscriptions", map[string]any{
		"user_id": buyer.ID,
		"plan_id": plan.ID,
		"status":  models.SubscriptionActive,
	})
}

func TestAdminAdjustsResellerCreditAndWritesTheLedger(t *testing.T) {
	client := tests.New(t)

	admin := client.Create(factories.User, func(u *models.User) {
		u.Role = models.RoleAdmin
	})
	reseller := client.Create(factories.User, func(u *models.User) {
		u.Role = models.RoleReseller
	})

	client.WithToken(issueToken(t, client, &admin)).
		PostJSON("/api/admin/credits", map[string]any{
			"user_id": reseller.ID,
			"amount":  10,
			"reason":  "top up",
		}).
		AssertOK().
		AssertJSONPath("balance", 10)

	client.AssertDatabaseHas("reseller_credits", map[string]any{
		"user_id": reseller.ID,
		"balance": 10,
	})
	client.AssertDatabaseHas("credit_transactions", map[string]any{
		"user_id":       reseller.ID,
		"amount":        10,
		"balance_after": 10,
		"reason":        "top up",
	})
}

func TestAdminCannotDriveCreditNegative(t *testing.T) {
	client := tests.New(t)

	admin := client.Create(factories.User, func(u *models.User) {
		u.Role = models.RoleAdmin
	})
	reseller := client.Create(factories.User, func(u *models.User) {
		u.Role = models.RoleReseller
	})

	client.WithToken(issueToken(t, client, &admin)).
		PostJSON("/api/admin/credits", map[string]any{
			"user_id": reseller.ID,
			"amount":  -5,
			"reason":  "clawback",
		}).
		AssertStatus(422)
}

func TestPlainUsersCannotReachAdminRoutes(t *testing.T) {
	client := tests.New(t)

	user := client.Create(factories.User)
	token := issueToken(t, client, &user)

	client.WithToken(token).GetJSON("/api/admin").AssertForbidden()
	client.WithToken(token).GetJSON("/api/admin/users").AssertForbidden()
	client.WithToken(token).PostJSON("/api/admin/credits", map[string]any{
		"user_id": user.ID,
		"amount":  5,
		"reason":  "self",
	}).AssertForbidden()
}

func TestAdminUsersAreListed(t *testing.T) {
	client := tests.New(t)

	admin := client.Create(factories.User, func(u *models.User) {
		u.Role = models.RoleAdmin
	})
	client.CreateMany(3, factories.User)

	res := client.WithToken(issueToken(t, client, &admin)).
		GetJSON("/api/admin/users").
		AssertOK().
		AssertJSONCount("", 4)

	listed := res.JSON[[]models.User]()
	found := false
	for _, u := range listed {
		if u.ID == admin.ID {
			found = true
		}
	}
	if !found {
		t.Fatal("expected the admin in the user listing")
	}
}
