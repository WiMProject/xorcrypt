package feature_test

import (
	"net/url"
	"strings"
	"testing"

	"go.laravel.com/laraveltest"
	"go.laravel.com/model"

	"app/database/factories"
	"app/models"
	"app/services"
	"app/tests"
)

const sampleScript = `local total = 0
for i = 1, 10 do
  total = total + i * 2
end
print("total", total)
`

func TestPlansArePubliclyListed(t *testing.T) {
	client := tests.New(t)
	client.Seed("plans")

	client.GetJSON("/api/plans").
		AssertOK().
		AssertJSONCount("", 6).
		AssertJSONPath("0.slug", "trial-3")
}

func TestRegistrationOpensASessionAndReportsMe(t *testing.T) {
	client := tests.New(t)

	client.Post("/register", url.Values{
		"name":                  {"Ada"},
		"email":                 {"Ada@Example.com"},
		"password":              {"correct-horse"},
		"password_confirmation": {"correct-horse"},
	}).AssertCreated()

	client.GetJSON("/me").
		AssertOK().
		AssertJSONPath("user.email", "ada@example.com").
		AssertJSONPath("user.role", models.RoleUser)
}

func TestEncodeRequiresAnActiveSubscription(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)

	client.ActingAs(&user).PostJSON("/encode", map[string]any{
		"name":    "demo",
		"source":  sampleScript,
		"profile": "standard",
	}).AssertForbidden()
}

func TestEncodeProducesOpaqueOutputForSubscribers(t *testing.T) {
	client := tests.New(t)
	client.Seed("plans")

	user := client.Create(factories.User)
	grantPlan(t, client, &user, "starter-10")

	res := client.ActingAs(&user).PostJSON("/encode", map[string]any{
		"name":    "demo",
		"source":  sampleScript,
		"profile": "standard",
		"seed":    42,
	}).AssertCreated()

	body := res.JSON[struct {
		Output   string `json:"output"`
		BytesIn  int    `json:"bytes_in"`
		BytesOut int    `json:"bytes_out"`
	}]()

	if body.Output == "" {
		t.Fatal("expected protected output")
	}
	if strings.Contains(body.Output, "total = total + i * 2") {
		t.Fatal("source body leaked into the output")
	}
	if body.BytesOut <= body.BytesIn {
		t.Fatalf("expected output to grow, got %d -> %d", body.BytesIn, body.BytesOut)
	}

	client.AssertDatabaseHas("encode_jobs", map[string]any{
		"user_id": user.ID,
		"status":  models.JobDone,
	})
}

func TestEncodeRejectsUnparsableSource(t *testing.T) {
	client := tests.New(t)
	client.Seed("plans")

	user := client.Create(factories.User)
	grantPlan(t, client, &user, "starter-10")

	client.ActingAs(&user).PostJSON("/encode", map[string]any{
		"name":   "broken",
		"source": "local x = ",
	}).AssertStatus(422)
}

func TestEncodeClampsProfileToThePlan(t *testing.T) {
	client := tests.New(t)
	client.Seed("plans")

	user := client.Create(factories.User)
	grantPlan(t, client, &user, "starter-10")

	client.ActingAs(&user).PostJSON("/encode", map[string]any{
		"name":    "clamped",
		"source":  sampleScript,
		"profile": "max",
	}).AssertCreated().AssertJSONPath("profile", "standard")
}

func TestTrialCanOnlyBeStartedOnce(t *testing.T) {
	client := tests.New(t)
	client.Seed("plans")

	user := client.Create(factories.User)

	client.ActingAs(&user).PostJSON("/trial", map[string]any{"days": 3}).AssertCreated()
	client.ActingAs(&user).PostJSON("/trial", map[string]any{"days": 7}).AssertStatus(422)
}

func TestAPIKeyAuthenticatesEncodeRequests(t *testing.T) {
	client := tests.New(t)
	client.Seed("plans")

	user := client.Create(factories.User)
	grantPlan(t, client, &user, "starter-10")

	res := client.ActingAs(&user).PostJSON("/keys", map[string]any{"name": "ci"}).AssertCreated()
	issued := res.JSON[struct {
		Token string `json:"token"`
	}]()

	client.WithToken(issued.Token).PostJSON("/api/encode", map[string]any{
		"name":   "from-token",
		"source": sampleScript,
	}).AssertCreated()
}

func TestEncodeIsRateLimitedPerUser(t *testing.T) {
	client := tests.New(t)
	client.Seed("plans")

	user := client.Create(factories.User)
	grantPlan(t, client, &user, "starter-10")

	for i := 0; i < 6; i++ {
		client.ActingAs(&user).PostJSON("/encode", map[string]any{
			"name":   "burst",
			"source": sampleScript,
		}).AssertCreated()
	}

	client.ActingAs(&user).PostJSON("/encode", map[string]any{
		"name":   "burst",
		"source": sampleScript,
	}).AssertStatus(429)
}

func TestUsageReportsWhatTheAccountHasSpent(t *testing.T) {
	client := tests.New(t)
	client.Seed("plans")

	user := client.Create(factories.User)
	grantPlan(t, client, &user, "starter-10")

	client.ActingAs(&user).PostJSON("/encode", map[string]any{
		"name":   "metered",
		"source": sampleScript,
	}).AssertCreated()

	client.ActingAs(&user).GetJSON("/usage").
		AssertOK().
		AssertJSONPath("jobs", 1).
		AssertJSONPath("profile", "standard").
		AssertJSONPath("max_bytes", 262144)
}

func grantPlan(t *testing.T, client *laraveltest.Client, user *models.User, slug string) {
	t.Helper()

	ctx := client.Context()

	plan, err := model.Query[models.Plan]().WhereEq("slug", slug).First(ctx)
	if err != nil {
		t.Fatalf("plan %s: %v", slug, err)
	}

	if _, err := services.From(ctx).StartSubscription(ctx, user.ID, plan.ID, models.SourceAdmin, plan.DurationDays); err != nil {
		t.Fatalf("grant %s: %v", slug, err)
	}
}
