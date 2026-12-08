package apikeys

import (
	"time"

	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/models"
	"app/services"
)

// User is a request guard that authenticates `Authorization: Bearer <key>`
// against the api_keys table. It returns nil for requests without a usable
// token so the caller can decide how to respond.
func User(r *web.Request) (*models.User, error) {
	token := r.BearerToken()
	if token == "" {
		return nil, nil
	}

	now := time.Now().UTC()

	key, err := model.Query[models.APIKey]().WhereEq("hash", services.HashToken(token)).First(r)
	if err != nil {
		if db.IsNotFound(err) {
			return nil, nil
		}
		return nil, err
	}
	if !key.Usable(now) {
		return nil, nil
	}

	user, err := model.Find[models.User](r, key.UserID)
	if err != nil {
		if db.IsNotFound(err) {
			return nil, nil
		}
		return nil, err
	}

	_, _ = model.Query[models.APIKey]().WhereEq("id", key.ID).Update(r, db.Values{"last_used_at": now})

	return &user, nil
}
