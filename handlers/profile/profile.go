package profile

import (
	"strings"

	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/models"
	"app/services"
)

// UpdateRequest carries the fields a user may change about themselves.
type UpdateRequest struct {
	Name  string `json:"name"`
	Phone string `json:"phone"`
}

func (f *UpdateRequest) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Name, rule.Max(120)),
		rule.Field(&f.Phone, rule.Max(20)),
	)
}

// Update saves the caller's display name and WhatsApp number.
func Update(r *web.Request) *web.Response {
	user := r.User[models.User]()
	if user == nil {
		return web.Abort(401)
	}

	form, err := r.Validate[UpdateRequest]()
	if err != nil {
		return web.Fail(err)
	}

	values := db.Values{}

	if name := strings.TrimSpace(form.Name); name != "" {
		values["name"] = name
	}

	if raw := strings.TrimSpace(form.Phone); raw != "" {
		normalized, err := services.NormalizePhone(raw)
		if err != nil {
			return web.Fail(web.Errorf(422, "That phone number doesn't look right."))
		}
		values["phone"] = normalized
	}

	if len(values) == 0 {
		return web.JSON(user)
	}

	if _, err := model.Query[models.User]().WhereEq("id", user.ID).Update(r, values); err != nil {
		return web.Fail(err)
	}

	updated, err := model.Find[models.User](r, user.ID)
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(updated)
}
