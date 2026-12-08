package trials

import (
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/models"
	"app/services"
)

// StoreRequest picks which trial length the user wants.
type StoreRequest struct {
	Days int64 `json:"days"`
}

func (f *StoreRequest) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Days, rule.Required, rule.In[int64](3, 7)),
	)
}

// Store opens a one-time trial subscription for the caller.
func Store(r *web.Request) *web.Response {
	user := r.User[models.User]()
	if user == nil {
		return web.Abort(401)
	}

	form, err := r.Validate[StoreRequest]()
	if err != nil {
		return web.Fail(err)
	}

	svc := services.From(r)

	used, err := svc.HasUsedTrial(r, user.ID)
	if err != nil {
		return web.Fail(err)
	}
	if used {
		return web.Fail(web.Errorf(422, "You have already used your trial."))
	}

	slug := "trial-3"
	if form.Days == 7 {
		slug = "trial-7"
	}

	plan, err := model.Query[models.Plan]().
		WhereEq("slug", slug).
		WhereEq("is_active", true).
		First(r)
	if err != nil {
		return web.Fail(err)
	}

	sub, err := svc.StartSubscription(r, user.ID, plan.ID, models.SourceTrial, plan.DurationDays)
	if err != nil {
		return web.Fail(err)
	}

	return web.Created(map[string]any{
		"subscription": sub,
		"plan":         plan,
		"ends_at":      sub.EndsAt,
	})
}
