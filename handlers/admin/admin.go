package admin

import (
	"go.laravel.com/auth"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/models"
	"app/policies"
	"app/services"
)

// Overview reports platform-wide counters.
func Overview(r *web.Request) *web.Response {
	if err := auth.Authorize(r, policies.ViewAdminDashboard()); err != nil {
		return web.Fail(err)
	}

	users, err := model.Query[models.User]().Count(r)
	if err != nil {
		return web.Fail(err)
	}
	jobs, err := model.Query[models.EncodeJob]().Count(r)
	if err != nil {
		return web.Fail(err)
	}
	active, err := model.Query[models.Subscription]().WhereEq("status", models.SubscriptionActive).Count(r)
	if err != nil {
		return web.Fail(err)
	}
	keys, err := model.Query[models.LicenseKey]().Count(r)
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(map[string]any{
		"users":         users,
		"jobs":          jobs,
		"subscriptions": active,
		"license_keys":  keys,
	})
}

// Users lists accounts newest first.
func Users(r *web.Request) *web.Response {
	if err := auth.Authorize(r, policies.ManageUsers()); err != nil {
		return web.Fail(err)
	}

	list, err := model.Query[models.User]().Latest("created_at").Limit(200).Get(r)
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(list)
}

// RoleRequest changes an account's role.
type RoleRequest struct {
	Role string `json:"role"`
}

func (f *RoleRequest) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Role, rule.Required, rule.In(models.RoleUser, models.RoleReseller, models.RoleAdmin)),
	)
}

// UpdateRole sets the role for a user.
func UpdateRole(r *web.Request) *web.Response {
	if err := auth.Authorize(r, policies.ManageUsers()); err != nil {
		return web.Fail(err)
	}

	form, err := r.Validate[RoleRequest]()
	if err != nil {
		return web.Fail(err)
	}

	target, err := model.Find[models.User](r, r.PathValue("user"))
	if err != nil {
		return web.Fail(err)
	}

	if _, err := model.Query[models.User]().
		WhereEq("id", target.ID).
		Update(r, db.Values{"role": form.Role}); err != nil {
		return web.Fail(err)
	}

	return web.JSON(map[string]any{"id": target.ID, "role": form.Role})
}

// GrantRequest opens a subscription without payment.
type GrantRequest struct {
	UserID int64 `json:"user_id"`
	PlanID int64 `json:"plan_id"`
}

func (f *GrantRequest) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.UserID, rule.Required, rule.Min(1)),
		rule.Field(&f.PlanID, rule.Required, rule.Min(1)),
	)
}

// Grant opens a subscription for a user.
func Grant(r *web.Request) *web.Response {
	if err := auth.Authorize(r, policies.ManageUsers()); err != nil {
		return web.Fail(err)
	}

	form, err := r.Validate[GrantRequest]()
	if err != nil {
		return web.Fail(err)
	}

	plan, err := model.Find[models.Plan](r, form.PlanID)
	if err != nil {
		return web.Fail(err)
	}

	sub, err := services.From(r).StartSubscription(r, form.UserID, plan.ID, models.SourceAdmin, plan.DurationDays)
	if err != nil {
		return web.Fail(err)
	}

	return web.Created(sub)
}

// CreditRequest adjusts a reseller's balance.
type CreditRequest struct {
	UserID int64  `json:"user_id"`
	Amount int64  `json:"amount"`
	Reason string `json:"reason"`
}

func (f *CreditRequest) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.UserID, rule.Required, rule.Min(1)),
		rule.Field(&f.Amount, rule.Required),
		rule.Field(&f.Reason, rule.Required, rule.Max(120)),
	)
}

// AdjustCredit adds or removes reseller credits and writes a ledger row.
func AdjustCredit(r *web.Request) *web.Response {
	if err := auth.Authorize(r, policies.ManageResellerCredit()); err != nil {
		return web.Fail(err)
	}

	form, err := r.Validate[CreditRequest]()
	if err != nil {
		return web.Fail(err)
	}

	credit, err := model.Query[models.ResellerCredit]().WhereEq("user_id", form.UserID).First(r)
	if err != nil && !db.IsNotFound(err) {
		return web.Fail(err)
	}

	balance := credit.Balance + form.Amount
	if balance < 0 {
		return web.Fail(web.Errorf(422, "Balance cannot go negative."))
	}

	if credit.ID == 0 {
		credit = models.ResellerCredit{UserID: form.UserID, Balance: balance}
		if err := model.Create(r, &credit); err != nil {
			return web.Fail(err)
		}
	} else if _, err := model.Query[models.ResellerCredit]().
		WhereEq("id", credit.ID).
		Update(r, db.Values{"balance": balance}); err != nil {
		return web.Fail(err)
	}

	tx := models.CreditTransaction{
		UserID:       form.UserID,
		Amount:       form.Amount,
		BalanceAfter: balance,
		Reason:       form.Reason,
	}
	if err := model.Create(r, &tx); err != nil {
		return web.Fail(err)
	}

	return web.JSON(map[string]any{"balance": balance})
}
