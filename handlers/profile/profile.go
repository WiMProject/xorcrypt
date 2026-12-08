package profile

import (
	"strings"

	"go.laravel.com/db"
	"go.laravel.com/hash"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/engine"
	"app/models"
	"app/services"
)

// UpdateRequest carries the fields a user may change about themselves.
type UpdateRequest struct {
	Name             string `json:"name"`
	Phone            string `json:"phone"`
	Headline         string `json:"headline"`
	DefaultProfile   string `json:"default_profile"`
	DefaultLayers    *int   `json:"default_layers"`
	DefaultWatermark string `json:"default_watermark"`
	DefaultBind      string `json:"default_bind"`
	ReduceMotion     *bool  `json:"reduce_motion"`
}

func (f *UpdateRequest) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Name, rule.Max(120)),
		rule.Field(&f.Phone, rule.Max(20)),
		rule.Field(&f.Headline, rule.Max(82)),
		rule.Field(&f.DefaultProfile, rule.In("", "light", "standard", "max")),
		rule.Field(&f.DefaultWatermark, rule.Max(120)),
		rule.Field(&f.DefaultBind, rule.Max(120)),
	)
}

// Update saves the caller's identity and their encode defaults.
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

	values["headline"] = strings.TrimSpace(form.Headline)

	if p := strings.ToLower(strings.TrimSpace(form.DefaultProfile)); p != "" {
		values["default_profile"] = p
	}

	if form.DefaultLayers != nil {
		values["default_layers"] = engine.ClampLayers(*form.DefaultLayers)
	}

	values["default_watermark"] = strings.TrimSpace(form.DefaultWatermark)
	values["default_bind"] = strings.TrimSpace(form.DefaultBind)

	if form.ReduceMotion != nil {
		values["reduce_motion"] = *form.ReduceMotion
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

// PasswordRequest rotates the caller's password.
type PasswordRequest struct {
	CurrentPassword string `json:"current_password"`
	Password        string `json:"password"`
}

func (f *PasswordRequest) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.CurrentPassword, rule.Required),
		rule.Field(&f.Password, rule.Required),
	)
}

// UpdatePassword verifies the current secret and stores a fresh hash.
func UpdatePassword(r *web.Request) *web.Response {
	user := r.User[models.User]()
	if user == nil {
		return web.Abort(401)
	}

	form, err := r.Validate[PasswordRequest]()
	if err != nil {
		return web.Fail(err)
	}

	if !hash.Check(form.CurrentPassword, user.Password) {
		return web.Fail(web.Errorf(422, "The current password does not match."))
	}

	if len(form.Password) < 8 {
		return web.Fail(web.Errorf(422, "Use at least 8 characters."))
	}

	hashed, err := hash.Make(r, form.Password)
	if err != nil {
		return web.Fail(web.Errorf(422, "%s", err.Error()))
	}

	if _, err := model.Query[models.User]().
		WhereEq("id", user.ID).
		Update(r, db.Values{"password": hashed}); err != nil {
		return web.Fail(err)
	}

	return web.JSON(map[string]any{"changed": true})
}
