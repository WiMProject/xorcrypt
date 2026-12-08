package keys

import (
	"time"

	"go.laravel.com/auth"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/models"
	"app/policies"
	"app/services"
)

// Index lists the caller's API keys without their hashes.
func Index(r *web.Request) *web.Response {
	user := r.User[models.User]()
	if user == nil {
		return web.Abort(401)
	}

	list, err := model.Query[models.APIKey]().
		WhereEq("user_id", user.ID).
		Latest("created_at").
		Get(r)
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(list)
}

// StoreRequest is the payload for creating a key.
type StoreRequest struct {
	Name      string `json:"name"`
	ExpiresAt *int64 `json:"expires_at"`
}

func (f *StoreRequest) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Name, rule.Required, rule.Max(120)),
	)
}

// Store issues a new API key. The plaintext token is returned once.
func Store(r *web.Request) *web.Response {
	user := r.User[models.User]()
	if user == nil {
		return web.Abort(401)
	}

	form, err := r.Validate[StoreRequest]()
	if err != nil {
		return web.Fail(err)
	}

	plain, prefix, hash, err := services.NewAPIKey()
	if err != nil {
		return web.Fail(err)
	}

	key := models.APIKey{
		UserID: user.ID,
		Name:   form.Name,
		Prefix: prefix,
		Hash:   hash,
	}
	if form.ExpiresAt != nil && *form.ExpiresAt > 0 {
		t := time.Unix(*form.ExpiresAt, 0).UTC()
		key.ExpiresAt = &t
	}

	if err := model.Create(r, &key); err != nil {
		return web.Fail(err)
	}

	return web.Created(map[string]any{
		"id":         key.ID,
		"name":       key.Name,
		"prefix":     key.Prefix,
		"token":      plain,
		"expires_at": key.ExpiresAt,
	})
}

// Destroy revokes one of the caller's keys.
func Destroy(r *web.Request) *web.Response {
	user := r.User[models.User]()
	if user == nil {
		return web.Abort(401)
	}

	key, err := model.Find[models.APIKey](r, r.PathValue("key"))
	if err != nil {
		return web.Fail(err)
	}
	if err := auth.Authorize(r, policies.DeleteAPIKey(&key)); err != nil {
		return web.Fail(err)
	}

	now := time.Now().UTC()
	if _, err := model.Query[models.APIKey]().
		WhereEq("id", key.ID).
		Update(r, map[string]any{"revoked_at": now, "updated_at": now}); err != nil {
		return web.Fail(err)
	}

	return web.NoContent()
}
