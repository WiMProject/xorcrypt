package routes

import (
	"net/http"

	"go.laravel.com/config"
	"go.laravel.com/routing"
	"go.laravel.com/web"

	"app/handlers/admin"
	"app/handlers/auth"
	"app/handlers/encode"
	"app/handlers/keys"
	"app/handlers/pages"
	"app/handlers/profile"
	"app/handlers/reseller"
	"app/handlers/trials"
	"app/handlers/usage"
)

func Web(route *routing.Router, cfg *config.Config) {
	// Public pages.
	route.Get("/", pages.Home)
	route.Get("/plans", pages.Plans)
	route.Get("/login", pages.Login)
	route.Get("/register", pages.Register)

	// Session lifecycle.
	route.Post("/register", auth.Register)
	route.Post("/login", auth.Login)
	route.Post("/logout", auth.Logout)

	// Workspace pages.
	route.Get("/dashboard", pages.Dashboard)
	route.Get("/encode", pages.Encode)
	route.Get("/jobs", pages.Jobs)
	route.Get("/jobs/{job}", pages.Job)
	route.Get("/keys", pages.Keys)
	route.Get("/reseller", pages.Reseller)
	route.Get("/admin", pages.Admin)
	route.Get("/profile", pages.Profile)

	// Workspace mutations, called from the page components.
	route.Get("/me", auth.Me)
	route.Get("/usage", usage.Show)
	route.Patch("/profile", profile.Update)
	route.Patch("/profile/password", profile.UpdatePassword)
	route.Post("/trial", trials.Store)

	route.Post("/encode", encode.Store)
	route.Delete("/jobs/{job}", encode.Destroy)

	route.Post("/keys", keys.Store)
	route.Delete("/keys/{key}", keys.Destroy)
	route.Post("/redeem", reseller.Redeem)

	route.Get("/reseller/keys", reseller.Index)
	route.Post("/reseller/keys", reseller.Generate)
	route.Delete("/reseller/keys/{key}", reseller.Revoke)

	route.Patch("/admin/users/{user}/role", admin.UpdateRole)
	route.Post("/admin/subscriptions", admin.Grant)
	route.Post("/admin/credits", admin.AdjustCredit)

	route.Fallback(func(*web.Request) *web.Response {
		return web.Abort(http.StatusNotFound)
	})
}
