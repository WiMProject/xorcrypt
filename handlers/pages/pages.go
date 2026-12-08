package pages

import (
	"time"

	"go.laravel.com/auth"
	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/models"
	"app/services"
)

// Home renders the landing page with the paid catalogue for the preview band.
func Home(r *web.Request) *web.Response {
	plans, err := model.Query[models.Plan]().
		WhereEq("is_active", true).
		OrderBy("sort_order").
		Get(r)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Welcome", inertia.Props{
		"plans": plans,
		"auth":  currentUser(r),
	})
}

// Plans renders the pricing page and the trial state of the caller.
func Plans(r *web.Request) *web.Response {
	plans, err := model.Query[models.Plan]().
		WhereEq("is_active", true).
		OrderBy("sort_order").
		Get(r)
	if err != nil {
		return web.Fail(err)
	}

	props := inertia.Props{
		"plans":     plans,
		"has_trial": false,
		"auth":      currentUser(r),
	}

	if user := r.User[models.User](); user != nil {
		used, err := services.From(r).HasUsedTrial(r, user.ID)
		if err != nil {
			return web.Fail(err)
		}
		props["has_trial"] = used
	}

	return inertia.Render("Plans", props)
}

// Login renders the sign-in form. Signed-in visitors go to the dashboard.
func Login(r *web.Request) *web.Response {
	if auth.Check(r) {
		return inertia.Location("/dashboard")
	}

	return inertia.Render("Login", inertia.Props{"auth": nil})
}

// Register renders the account form.
func Register(r *web.Request) *web.Response {
	if auth.Check(r) {
		return inertia.Location("/dashboard")
	}

	return inertia.Render("Register", inertia.Props{"auth": nil})
}

// Dashboard shows the active window, usage totals and the last few jobs.
func Dashboard(r *web.Request) *web.Response {
	user, denied := requireUser(r)
	if denied != nil {
		return denied
	}

	access, err := services.From(r).Access(r, user)
	if err != nil {
		return web.Fail(err)
	}

	jobs, err := model.Query[models.EncodeJob]().WhereEq("user_id", user.ID).Count(r)
	if err != nil {
		return web.Fail(err)
	}

	recentCount, err := model.Query[models.EncodeJob]().
		WhereEq("user_id", user.ID).
		WhereGe("created_at", monthAgo()).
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

	recent, err := model.Query[models.EncodeJob]().
		WhereEq("user_id", user.ID).
		Latest("created_at").
		Limit(5).
		Get(r)
	if err != nil {
		return web.Fail(err)
	}

	usedTrial, err := services.From(r).HasUsedTrial(r, user.ID)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Dashboard", inertia.Props{
		"access":    accessProps(access),
		"usage":     usageProps(jobs, recentCount, bytesIn, bytesOut),
		"recent":    recent,
		"has_trial": !usedTrial,
		"auth":      user,
	})
}

// Encode renders the editor with the caller's profile ceiling.
func Encode(r *web.Request) *web.Response {
	user, denied := requireUser(r)
	if denied != nil {
		return denied
	}

	access, err := services.From(r).Access(r, user)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Encode", inertia.Props{
		"access": accessProps(access),
		"auth":   user,
	})
}

// Jobs renders the job history table.
func Jobs(r *web.Request) *web.Response {
	user, denied := requireUser(r)
	if denied != nil {
		return denied
	}

	jobs, err := model.Query[models.EncodeJob]().
		WhereEq("user_id", user.ID).
		Latest("created_at").
		Limit(100).
		Get(r)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Jobs", inertia.Props{
		"jobs": jobs,
		"auth": user,
	})
}

// Job renders one protected payload.
func Job(r *web.Request) *web.Response {
	user, denied := requireUser(r)
	if denied != nil {
		return denied
	}

	job, err := model.Query[models.EncodeJob]().
		WhereEq("id", r.PathValue("job")).
		WhereEq("user_id", user.ID).
		First(r)
	if err != nil {
		if db.IsNotFound(err) {
			return web.Abort(404)
		}
		return web.Fail(err)
	}

	return inertia.Render("JobShow", inertia.Props{
		"job": map[string]any{
			"id":         job.ID,
			"name":       job.Name,
			"profile":    job.Profile,
			"status":     job.Status,
			"bytes_in":   job.BytesIn,
			"bytes_out":  job.BytesOut,
			"stats":      job.Stats,
			"output":     job.Output,
			"created_at": job.CreatedAt,
		},
		"auth": user,
	})
}

// Keys renders the API tokens and the license redemption form.
func Keys(r *web.Request) *web.Response {
	user, denied := requireUser(r)
	if denied != nil {
		return denied
	}

	keys, err := model.Query[models.APIKey]().
		WhereEq("user_id", user.ID).
		Latest("created_at").
		Get(r)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Keys", inertia.Props{
		"keys": keys,
		"auth": user,
	})
}

// Reseller renders the reseller console for accounts that may issue keys.
func Reseller(r *web.Request) *web.Response {
	user, denied := requireUser(r)
	if denied != nil {
		return denied
	}
	if !user.IsReseller() {
		return inertia.Location("/dashboard")
	}

	credit, err := model.Query[models.ResellerCredit]().WhereEq("user_id", user.ID).First(r)
	if err != nil && !db.IsNotFound(err) {
		return web.Fail(err)
	}

	ledger, err := model.Query[models.CreditTransaction]().
		WhereEq("user_id", user.ID).
		Latest("created_at").
		Limit(50).
		Get(r)
	if err != nil {
		return web.Fail(err)
	}

	keys, err := model.Query[models.LicenseKey]().
		WhereEq("reseller_id", user.ID).
		Latest("created_at").
		Limit(100).
		Get(r)
	if err != nil {
		return web.Fail(err)
	}

	plans, err := model.Query[models.Plan]().
		WhereEq("is_active", true).
		WhereEq("is_trial", false).
		OrderBy("sort_order").
		Get(r)
	if err != nil {
		return web.Fail(err)
	}

	unused, err := model.Query[models.LicenseKey]().
		WhereEq("reseller_id", user.ID).
		WhereEq("status", models.LicenseUnused).
		Count(r)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Reseller", inertia.Props{
		"balance": credit.Balance,
		"unused":  unused,
		"ledger":  ledger,
		"keys":    keys,
		"plans":   plans,
		"auth":    user,
	})
}

// Admin renders the platform console.
func Admin(r *web.Request) *web.Response {
	user, denied := requireUser(r)
	if denied != nil {
		return denied
	}
	if !user.IsAdmin() {
		return inertia.Location("/dashboard")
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
	licenseKeys, err := model.Query[models.LicenseKey]().Count(r)
	if err != nil {
		return web.Fail(err)
	}

	accounts, err := model.Query[models.User]().Latest("created_at").Limit(200).Get(r)
	if err != nil {
		return web.Fail(err)
	}

	plans, err := model.Query[models.Plan]().WhereEq("is_active", true).OrderBy("sort_order").Get(r)
	if err != nil {
		return web.Fail(err)
	}

	resellers, err := model.Query[models.LicenseKey]().WhereEq("status", models.LicenseUnused).Count(r)
	if err != nil {
		return web.Fail(err)
	}

	since := time.Now().UTC().Truncate(24*time.Hour).AddDate(0, 0, -13)
	recentJobs, err := model.Query[models.EncodeJob]().
		WhereGe("created_at", since).
		OrderByDesc("created_at").
		Limit(2000).
		Get(r)
	if err != nil {
		return web.Fail(err)
	}

	series := make([]map[string]any, 0, 14)
	buckets := map[string]int{}
	for _, job := range recentJobs {
		buckets[job.CreatedAt.UTC().Format("2006-01-02")]++
	}
	for i := 0; i < 14; i++ {
		day := since.AddDate(0, 0, i)
		key := day.Format("2006-01-02")
		series = append(series, map[string]any{"day": key, "count": buckets[key]})
	}

	shipping, err := model.Query[models.EncodeJob]().Latest("created_at").Limit(8).Get(r)
	if err != nil {
		return web.Fail(err)
	}

	roleCounts := map[string]int{}
	for _, account := range accounts {
		roleCounts[account.Role]++
	}

	return inertia.Render("Admin", inertia.Props{
		"counters": map[string]any{
			"users":         users,
			"jobs":          jobs,
			"subscriptions": active,
			"license_keys":  licenseKeys,
			"unused_keys":   resellers,
			"admins":        roleCounts[models.RoleAdmin],
			"resellers":     roleCounts[models.RoleReseller],
		},
		"series":   series,
		"shipping": shipping,
		"users":    accounts,
		"plans":    plans,
		"auth":     user,
	})
}

// Profile renders the account form.
func Profile(r *web.Request) *web.Response {
	user, denied := requireUser(r)
	if denied != nil {
		return denied
	}

	access, err := services.From(r).Access(r, user)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Profile", inertia.Props{
		"account": user,
		"access":  accessProps(access),
		"auth":    user,
	})
}

func requireUser(r *web.Request) (*models.User, *web.Response) {
	if err := auth.Authenticated(r); err != nil {
		return nil, inertia.Location("/login")
	}

	user := r.User[models.User]()
	if user == nil {
		return nil, inertia.Location("/login")
	}

	return user, nil
}

func currentUser(r *web.Request) any {
	if !auth.Check(r) {
		return nil
	}
	return r.User[models.User]()
}

func accessProps(access *services.Access) map[string]any {
	if access == nil {
		return map[string]any{
			"plan":         nil,
			"subscription": nil,
			"expires_at":   nil,
			"profile":      "",
			"max_bytes":    0,
			"max_layers":   2,
			"unlimited":    false,
		}
	}

	return map[string]any{
		"plan":         access.Plan,
		"subscription": access.Subscription,
		"expires_at":   access.ExpiresAt(),
		"profile":      access.Profile(),
		"max_bytes":    access.MaxBytes(),
		"max_layers":   access.MaxLayers(),
		"unlimited":    access.Unlimited(),
	}
}

func usageProps(jobs, recent int, bytesIn, bytesOut int64) map[string]any {
	return map[string]any{
		"jobs":      jobs,
		"jobs_30d":  recent,
		"bytes_in":  bytesIn,
		"bytes_out": bytesOut,
	}
}

func monthAgo() time.Time {
	return time.Now().UTC().Truncate(24*time.Hour).AddDate(0, 0, -30)
}
