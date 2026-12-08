package feature_test

import (
	"testing"

	"app/database/factories"
	"app/models"
	"app/tests"
)

func TestWorkspacePagesRenderForASubscriber(t *testing.T) {
	client := tests.New(t)
	client.Seed("plans")

	user := client.Create(factories.User)
	grantPlan(t, client, &user, "starter-10")

	for _, path := range []string{"/dashboard", "/encode", "/jobs", "/keys", "/profile"} {
		client.ActingAs(&user).Get(path).AssertOK()
	}
}

func TestResellerPanelRendersForAReseller(t *testing.T) {
	client := tests.New(t)
	client.Seed("plans")

	reseller := client.Create(factories.User, func(u *models.User) {
		u.Role = models.RoleReseller
	})

	client.ActingAs(&reseller).Get("/reseller").AssertOK()
}

func TestAdminPanelRendersForAnAdmin(t *testing.T) {
	client := tests.New(t)
	client.Seed("plans")

	admin := client.Create(factories.User, func(u *models.User) {
		u.Role = models.RoleAdmin
	})

	client.ActingAs(&admin).Get("/admin").AssertOK()
}
