package auth

import (
	"errors"
	"strings"

	"go.laravel.com/auth"
	"go.laravel.com/hash"
	"go.laravel.com/model"
	"go.laravel.com/rate"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/models"
	"app/services"
)

// SignUp is the registration form.
type SignUp struct {
	Name     string `json:"name"`
	Email    string `json:"email" transform:"lowercase"`
	Phone    string `json:"phone"`
	Password string `json:"password"`
}

func (f *SignUp) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Name, rule.Required, rule.Max(120)),
		rule.Field(&f.Email, rule.Required, rule.Email, model.Unique[models.User]()),
		rule.Field(&f.Phone, rule.Max(20)),
		rule.Field(&f.Password, rule.Required, rule.Min(8), hash.Password, rule.Confirmed),
	)
}

// Register creates an account and logs it in.
func Register(r *web.Request) *web.Response {
	form, err := r.Validate[SignUp]()
	if err != nil {
		return web.Fail(err)
	}

	phone := ""
	if strings.TrimSpace(form.Phone) != "" {
		normalized, err := services.NormalizePhone(form.Phone)
		if err != nil {
			return web.Fail(web.Errorf(422, "That phone number doesn't look right."))
		}
		phone = normalized
	}

	hashed, err := hash.Make(r, form.Password)
	if err != nil {
		return web.Fail(err)
	}

	user := models.User{Name: form.Name, Email: form.Email, Phone: phone, Password: hashed, Role: models.RoleUser}
	if err := model.Create(r, &user); err != nil {
		return web.Fail(err)
	}

	if err := auth.Login(r, &user, false); err != nil {
		return web.Fail(err)
	}

	return web.Created(user)
}

// SignIn is the login form.
type SignIn struct {
	Email    string `json:"email" transform:"lowercase"`
	Password string `json:"password"`
	Remember bool   `json:"remember"`
}

func (f *SignIn) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Email, rule.Required, rule.Email),
		rule.Field(&f.Password, rule.Required),
	)
}

// Login checks credentials and opens a session.
func Login(r *web.Request) *web.Response {
	form, err := r.Validate[SignIn]()
	if err != nil {
		return web.Fail(err)
	}

	limit := rate.PerMinute(5)
	key := "login:" + strings.ToLower(form.Email) + "|" + r.IP()

	if _, err := rate.Check(r, key, limit); err != nil {
		if tooMany, ok := errors.AsType[*rate.TooManyAttemptsError](err); ok {
			return web.Fail(tooMany.On("email", "Too many login attempts. Try again later."))
		}
		return web.Fail(err)
	}

	if err := auth.Attempt(r, form.Email, form.Password, form.Remember); err != nil {
		_ = rate.Hit(r, key, limit)
		return web.Fail(err)
	}

	_ = rate.Clear(r, key)

	user := models.CurrentUser(r)
	return web.JSON(user)
}

// Logout ends the current session.
func Logout(r *web.Request) *web.Response {
	if err := auth.Logout(r); err != nil {
		return web.Fail(err)
	}
	return web.NoContent()
}

// Me reports the caller, their entitlement, and their usage.
func Me(r *web.Request) *web.Response {
	user := r.User[models.User]()
	if user == nil {
		return web.Abort(401)
	}

	access, err := services.From(r).Access(r, user)
	if err != nil {
		return web.Fail(err)
	}

	used, err := model.Query[models.EncodeJob]().WhereEq("user_id", user.ID).Count(r)
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(map[string]any{
		"user":         user,
		"plan":         access.Plan,
		"subscription": access.Subscription,
		"expires_at":   access.ExpiresAt(),
		"max_bytes":    access.MaxBytes(),
		"profile":      access.Profile(),
		"jobs":         used,
	})
}
