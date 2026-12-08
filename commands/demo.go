package commands

import (
	"context"
	"fmt"
	"time"

	"go.laravel.com/console"
	"go.laravel.com/db"
	"go.laravel.com/hash"
	"go.laravel.com/model"

	"app/models"
)

// Demo creates one account per role with a known password, plus the rows each
// role needs to be useful: a trial window, a paid window, reseller credits.
// Running it again leaves an existing password alone.
type Demo struct{}

func (*Demo) Name() string { return "xorcist:demo" }
func (*Demo) Description() string {
	return "Create demo accounts for the user, reseller and admin roles"
}

func (*Demo) Run(ctx context.Context, c *console.Console) error {
	accounts := []struct {
		Email string
		Name  string
		Role  string
		Phone string
	}{
		{"user@xorcrypt.test", "Demo User", models.RoleUser, "6287819471008"},
		{"reseller@xorcrypt.test", "Demo Reseller", models.RoleReseller, "6287819471008"},
		{"admin@xorcrypt.test", "Demo Admin", models.RoleAdmin, "6287819471008"},
	}

	hashed, err := hash.Make(ctx, "password")
	if err != nil {
		return err
	}

	now := time.Now()

	for _, a := range accounts {
		user, err := model.Query[models.User]().WhereEq("email", a.Email).First(ctx)
		if err != nil && !db.IsNotFound(err) {
			return err
		}

		if db.IsNotFound(err) {
			user = models.User{
				Name:            a.Name,
				Email:           a.Email,
				EmailVerifiedAt: &now,
				Password:        hashed,
				Role:            a.Role,
				Phone:           a.Phone,
			}
			if err := model.Create(ctx, &user); err != nil {
				return err
			}
		} else {
			if err := model.Update(ctx, &user, db.Values{
				"name":  a.Name,
				"role":  a.Role,
				"phone": a.Phone,
			}); err != nil {
				return err
			}
			user.Name = a.Name
			user.Role = a.Role
			user.Phone = a.Phone
		}

		if user.IsReseller() {
			if err := ensureCredits(ctx, user.ID); err != nil {
				return err
			}
		}

		if err := ensureWindow(ctx, &user, now); err != nil {
			return err
		}

		c.Line(fmt.Sprintf("%-22s %-9s id=%d  password: password", a.Email, a.Role, user.ID))
	}

	c.Line("")
	c.Line("user@xorcrypt.test      trial window, 7 days")
	c.Line("reseller@xorcrypt.test  trial window, 250 credits, reseller tools")
	c.Line("admin@xorcrypt.test     unlimited access, admin tools")

	return nil
}

func ensureCredits(ctx context.Context, userID int64) error {
	credit, err := model.Query[models.ResellerCredit]().WhereEq("user_id", userID).First(ctx)
	if err != nil && !db.IsNotFound(err) {
		return err
	}

	if db.IsNotFound(err) {
		return model.Create(ctx, &models.ResellerCredit{UserID: userID, Balance: 250})
	}

	if credit.Balance == 0 {
		return model.Update(ctx, &credit, db.Values{"balance": int64(250)})
	}

	return nil
}

func ensureWindow(ctx context.Context, user *models.User, now time.Time) error {
	if user.IsAdmin() {
		return nil
	}

	existing, err := model.Query[models.Subscription]().
		WhereEq("user_id", user.ID).
		WhereEq("status", models.SubscriptionActive).
		First(ctx)
	if err != nil && !db.IsNotFound(err) {
		return err
	}
	if err == nil && (existing.EndsAt == nil || existing.EndsAt.After(now)) {
		return nil
	}

	slug := "pro-20"
	source := models.SourcePurchase
	if user.Role == models.RoleUser {
		slug = "trial-7"
		source = models.SourceTrial
	}

	plan, err := model.Query[models.Plan]().WhereEq("slug", slug).First(ctx)
	if err != nil {
		return err
	}

	ends := now.AddDate(0, 0, int(plan.DurationDays))

	return model.Create(ctx, &models.Subscription{
		UserID:   user.ID,
		PlanID:   plan.ID,
		Status:   models.SubscriptionActive,
		Source:   source,
		StartsAt: now,
		EndsAt:   &ends,
	})
}
