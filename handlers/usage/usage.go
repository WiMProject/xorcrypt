package usage

import (
	"time"

	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/models"
	"app/services"
)

// Show reports the caller's entitlement plus what they have spent of it.
func Show(r *web.Request) *web.Response {
	user := r.User[models.User]()
	if user == nil {
		return web.Abort(401)
	}

	access, err := services.From(r).Access(r, user)
	if err != nil {
		return web.Fail(err)
	}

	jobs, err := model.Query[models.EncodeJob]().WhereEq("user_id", user.ID).Count(r)
	if err != nil {
		return web.Fail(err)
	}

	month := time.Now().UTC().Truncate(24*time.Hour).AddDate(0, 0, -30)
	recent, err := model.Query[models.EncodeJob]().
		WhereEq("user_id", user.ID).
		WhereGe("created_at", month).
		Count(r)
	if err != nil {
		return web.Fail(err)
	}

	bytesIn, err := model.Query[models.EncodeJob]().WhereEq("user_id", user.ID).Sum[int64](r, "bytes_in")
	if err != nil {
		return web.Fail(err)
	}
	bytesOut, err := model.Query[models.EncodeJob]().WhereEq("user_id", user.ID).Sum[int64](r, "bytes_out")
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(map[string]any{
		"plan":         access.Plan,
		"subscription": access.Subscription,
		"expires_at":   access.ExpiresAt(),
		"profile":      access.Profile(),
		"max_bytes":    access.MaxBytes(),
		"jobs":         jobs,
		"jobs_30d":     recent,
		"bytes_in":     bytesIn,
		"bytes_out":    bytesOut,
	})
}
