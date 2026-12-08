package feature_test

import (
	"strconv"
	"testing"

	"go.laravel.com/laraveltest"
	"go.laravel.com/model"

	"app/database/factories"
	"app/models"
	"app/tests"
)

func TestResellerGeneratesKeysAndPaysWithCredit(t *testing.T) {
	client := tests.New(t)
	client.Seed("plans")

	reseller := client.Create(factories.User, func(u *models.User) {
		u.Role = models.RoleReseller
	})
	grantCredit(t, client, &reseller, 5)

	plan := findPlan(t, client, "starter-10")
	token := issueToken(t, client, &reseller)

	res := client.WithToken(token).PostJSON("/api/reseller/keys", map[string]any{
		"plan_id":  plan.ID,
		"quantity": 3,
	}).AssertCreated()

	body := res.JSON[struct {
		Count int      `json:"count"`
		Keys  []string `json:"keys"`
	}]()
	if body.Count != 3 || len(body.Keys) != 3 {
		t.Fatalf("expected 3 keys, got %d", body.Count)
	}
	for _, key := range body.Keys {
		if len(key) != 19 {
			t.Fatalf("unexpected key shape: %q", key)
		}
	}

	client.AssertDatabaseHas("reseller_credits", map[string]any{
		"user_id": reseller.ID,
		"balance": 2,
	})
	client.AssertDatabaseHas("credit_transactions", map[string]any{
		"user_id":       reseller.ID,
		"amount":        -3,
		"balance_after": 2,
	})
	client.AssertDatabaseHas("license_keys", map[string]any{
		"reseller_id": reseller.ID,
		"status":      models.LicenseUnused,
	})
}

func TestResellerKeyListReturnsWhatWasIssued(t *testing.T) {
	client := tests.New(t)
	client.Seed("plans")

	reseller := client.Create(factories.User, func(u *models.User) {
		u.Role = models.RoleReseller
	})
	grantCredit(t, client, &reseller, 3)

	plan := findPlan(t, client, "starter-10")
	client.ActingAs(&reseller).PostJSON("/reseller/keys", map[string]any{
		"plan_id":  plan.ID,
		"quantity": 2,
	}).AssertCreated()

	client.ActingAs(&reseller).GetJSON("/reseller/keys").
		AssertOK().
		AssertJSONCount("", 2)
}

func TestResellerCannotSpendMoreCreditThanItHas(t *testing.T) {
	client := tests.New(t)
	client.Seed("plans")

	reseller := client.Create(factories.User, func(u *models.User) {
		u.Role = models.RoleReseller
	})
	grantCredit(t, client, &reseller, 1)

	plan := findPlan(t, client, "starter-10")
	token := issueToken(t, client, &reseller)

	client.WithToken(token).PostJSON("/api/reseller/keys", map[string]any{
		"plan_id":  plan.ID,
		"quantity": 2,
	}).AssertStatus(402)
}

func TestPlainUsersCannotGenerateKeys(t *testing.T) {
	client := tests.New(t)
	client.Seed("plans")

	user := client.Create(factories.User)
	plan := findPlan(t, client, "starter-10")
	token := issueToken(t, client, &user)

	client.WithToken(token).PostJSON("/api/reseller/keys", map[string]any{
		"plan_id":  plan.ID,
		"quantity": 1,
	}).AssertForbidden()
}

func TestLicenseKeyRedeemsIntoASubscriptionOnce(t *testing.T) {
	client := tests.New(t)
	client.Seed("plans")

	reseller := client.Create(factories.User, func(u *models.User) {
		u.Role = models.RoleReseller
	})
	grantCredit(t, client, &reseller, 1)

	plan := findPlan(t, client, "starter-10")
	issued := client.WithToken(issueToken(t, client, &reseller)).
		PostJSON("/api/reseller/keys", map[string]any{
			"plan_id":  plan.ID,
			"quantity": 1,
		}).AssertCreated().JSON[struct {
		Keys []string `json:"keys"`
	}]()
	key := issued.Keys[0]

	buyer := client.Create(factories.User)

	client.ActingAs(&buyer).PostJSON("/redeem", map[string]any{"key": key}).AssertOK()

	client.AssertDatabaseHas("license_keys", map[string]any{
		"key":         key,
		"status":      models.LicenseRedeemed,
		"redeemed_by": buyer.ID,
	})
	client.AssertDatabaseHas("subscriptions", map[string]any{
		"user_id": buyer.ID,
		"plan_id": plan.ID,
		"status":  models.SubscriptionActive,
		"source":  models.SourceReseller,
	})

	other := client.Create(factories.User)
	client.ActingAs(&other).PostJSON("/redeem", map[string]any{"key": key}).AssertStatus(422)
}

func TestResellerRevokesOnlyUnusedKeys(t *testing.T) {
	client := tests.New(t)
	client.Seed("plans")

	reseller := client.Create(factories.User, func(u *models.User) {
		u.Role = models.RoleReseller
	})
	grantCredit(t, client, &reseller, 2)

	plan := findPlan(t, client, "starter-10")
	keys := client.WithToken(issueToken(t, client, &reseller)).
		PostJSON("/api/reseller/keys", map[string]any{
			"plan_id":  plan.ID,
			"quantity": 2,
		}).AssertCreated().JSON[struct {
		Keys []string `json:"keys"`
	}]()

	stored, err := model.Query[models.LicenseKey]().
		WhereEq("key", keys.Keys[0]).
		First(client.Context())
	if err != nil {
		t.Fatalf("load key: %v", err)
	}

	client.WithToken(issueToken(t, client, &reseller)).
		Delete("/api/reseller/keys/" + strconv.FormatInt(stored.ID, 10)).AssertNoContent()

	client.AssertDatabaseHas("license_keys", map[string]any{
		"id":     stored.ID,
		"status": models.LicenseRevoked,
	})

	client.WithToken(issueToken(t, client, &reseller)).
		Delete("/api/reseller/keys/" + strconv.FormatInt(stored.ID, 10)).AssertStatus(422)
}

func grantCredit(t *testing.T, client *laraveltest.Client, user *models.User, amount int64) {
	t.Helper()

	credit := models.ResellerCredit{UserID: user.ID, Balance: amount}
	if err := model.Create(client.Context(), &credit); err != nil {
		t.Fatalf("credit: %v", err)
	}
}

func findPlan(t *testing.T, client *laraveltest.Client, slug string) models.Plan {
	t.Helper()

	plan, err := model.Query[models.Plan]().WhereEq("slug", slug).First(client.Context())
	if err != nil {
		t.Fatalf("plan %s: %v", slug, err)
	}
	return plan
}

// issueToken mints an API key for the user and returns its plaintext token.
func issueToken(t *testing.T, client *laraveltest.Client, user *models.User) string {
	t.Helper()

	issued := client.ActingAs(user).
		PostJSON("/keys", map[string]any{"name": "test"}).
		AssertCreated().
		JSON[struct {
		Token string `json:"token"`
	}]()

	return issued.Token
}
