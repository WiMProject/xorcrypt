package routes

import (
	laravel "go.laravel.com"
	"go.laravel.com/auth"
	"go.laravel.com/config"
	"go.laravel.com/routing"
	"go.laravel.com/web"

	"app/handlers/admin"
	"app/handlers/apikeys"
	session "app/handlers/auth"
	"app/handlers/encode"
	"app/handlers/keys"
	"app/handlers/plans"
	"app/handlers/profile"
	"app/handlers/reseller"
	"app/handlers/usage"
)

func API(route *routing.Router, cfg *config.Config) {
	route.Get("/version", version)
	route.Get("/plans", plans.Index)

	route.Middleware(auth.Via(apikeys.User)).Group(func(route *routing.Router) {
		route.Get("/me", session.Me)
		route.Get("/usage", usage.Show)
		route.Patch("/profile", profile.Update)

		route.Post("/encode", encode.Store)
		route.Get("/jobs", encode.Index)
		route.Get("/jobs/{job}", encode.Show)
		route.Delete("/jobs/{job}", encode.Destroy)

		route.Get("/keys", keys.Index)
		route.Post("/keys", keys.Store)
		route.Delete("/keys/{key}", keys.Destroy)

		route.Post("/redeem", reseller.Redeem)

		route.Get("/reseller", reseller.Overview)
		route.Post("/reseller/keys", reseller.Generate)
		route.Get("/reseller/keys", reseller.Index)
		route.Delete("/reseller/keys/{key}", reseller.Revoke)

		route.Get("/admin", admin.Overview)
		route.Get("/admin/users", admin.Users)
		route.Patch("/admin/users/{user}/role", admin.UpdateRole)
		route.Post("/admin/subscriptions", admin.Grant)
		route.Post("/admin/credits", admin.AdjustCredit)
	})
}

func version(*web.Request) *web.Response {
	return web.JSON(map[string]string{"laravel": laravel.Version})
}
