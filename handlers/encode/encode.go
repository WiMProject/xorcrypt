package encode

import (
	"encoding/json"
	"strconv"

	"go.laravel.com/model"
	"go.laravel.com/rate"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/engine"
	"app/models"
	"app/services"
)

// maxSourceBytes is a hard ceiling regardless of plan, to bound CPU per request.
const maxSourceBytes = 2 * 1024 * 1024

// StoreRequest is the payload accepted by Store.
type StoreRequest struct {
	Name       string `json:"name"`
	Source     string `json:"source"`
	Profile    string `json:"profile"`
	Layers     *int   `json:"layers"`
	Seed       int64  `json:"seed"`
	Watermark  string `json:"watermark"`
	Bind       string `json:"bind"`
	ExpiresAt  *int64 `json:"expires_at"`
	AntiDebug  *bool  `json:"anti_debug"`
	AntiTamper *bool  `json:"anti_tamper"`
	Pack       *bool  `json:"pack"`
	Sigil      *bool  `json:"sigil"`
}

func (f *StoreRequest) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Name, rule.Required, rule.Max(120)),
		rule.Field(&f.Source, rule.Required),
		rule.Field(&f.Profile, rule.In("light", "standard", "max")),
		rule.Field(&f.Watermark, rule.Max(120)),
	)
}

// Store protects a Lua source and records the result.
func Store(r *web.Request) *web.Response {
	user := r.User[models.User]()
	if user == nil {
		return web.Abort(401)
	}

	if _, err := rate.Attempt(r, "encode:"+strconv.FormatInt(user.ID, 10), rate.PerMinute(6), rate.PerHour(60)); err != nil {
		return web.Fail(err)
	}

	form, err := r.Validate[StoreRequest]()
	if err != nil {
		return web.Fail(err)
	}
	if len(form.Source) > maxSourceBytes {
		return web.Fail(web.Errorf(413, "Source is larger than the %d byte ceiling.", maxSourceBytes))
	}

	svc := services.From(r)
	access, err := svc.Access(r, user)
	if err != nil {
		return web.Fail(err)
	}
	if !access.Unlimited() && access.Plan == nil {
		return web.Fail(web.Errorf(403, "An active subscription is required to protect code."))
	}
	if err := access.CheckPayload(len(form.Source)); err != nil {
		return web.Fail(web.Errorf(413, "Source exceeds this plan's %d byte limit.", access.MaxBytes()))
	}

	profile := access.ClampProfile(form.Profile)
	opts := engine.OptionsForProfile(engine.Profile(profile))
	opts.Seed = form.Seed
	opts.Watermark = form.Watermark
	if form.Layers != nil {
		opts.Layers = access.ClampLayers(*form.Layers)
	} else {
		opts.Layers = access.ClampLayers(opts.Layers)
	}
	if form.AntiDebug != nil {
		opts.AntiDebug = *form.AntiDebug
	}
	if form.AntiTamper != nil {
		opts.AntiTamper = *form.AntiTamper
	}
	if form.Pack != nil {
		opts.Pack = *form.Pack
	}
	if form.Sigil != nil {
		opts.Sigil = *form.Sigil
	}
	if form.Bind != "" {
		opts.License = &engine.License{
			Bind:    form.Bind,
			Expect:  engine.BindChecksum(form.Bind),
			Expires: expiresValue(form.ExpiresAt),
		}
	}

	res, err := engine.Protect(form.Source, opts)
	if err != nil {
		return web.Fail(web.Errorf(422, "This source could not be parsed: %s", err.Error()))
	}

	stats, _ := json.Marshal(res.Stats)

	job := models.EncodeJob{
		UserID:   user.ID,
		Name:     form.Name,
		Profile:  profile,
		Status:   models.JobDone,
		BytesIn:  int64(res.Stats.BytesIn),
		BytesOut: int64(res.Stats.BytesOut),
	}
	statsText := string(stats)
	job.Stats = &statsText
	output := res.Source
	job.Output = &output

	if err := model.Create(r, &job); err != nil {
		return web.Fail(err)
	}

	return web.Created(map[string]any{
		"id":        job.ID,
		"name":      job.Name,
		"profile":   job.Profile,
		"bytes_in":  job.BytesIn,
		"bytes_out": job.BytesOut,
		"stats":     res.Stats,
		"output":    res.Source,
	})
}

// Index lists the caller's recent jobs, newest first.
func Index(r *web.Request) *web.Response {
	user := r.User[models.User]()
	if user == nil {
		return web.Abort(401)
	}

	jobs, err := model.Query[models.EncodeJob]().
		WhereEq("user_id", user.ID).
		Latest("created_at").
		Limit(100).
		Get(r)
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(jobs)
}

// Show returns one job including its protected output.
func Show(r *web.Request) *web.Response {
	user := r.User[models.User]()
	if user == nil {
		return web.Abort(401)
	}

	job, err := model.Query[models.EncodeJob]().
		WhereEq("id", r.PathValue("job")).
		WhereEq("user_id", user.ID).
		First(r)
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(map[string]any{
		"id":         job.ID,
		"name":       job.Name,
		"profile":    job.Profile,
		"status":     job.Status,
		"bytes_in":   job.BytesIn,
		"bytes_out":  job.BytesOut,
		"stats":      job.Stats,
		"output":     job.Output,
		"created_at": job.CreatedAt,
	})
}

// Destroy removes one of the caller's jobs.
func Destroy(r *web.Request) *web.Response {
	user := r.User[models.User]()
	if user == nil {
		return web.Abort(401)
	}

	if _, err := model.Query[models.EncodeJob]().
		WhereEq("id", r.PathValue("job")).
		WhereEq("user_id", user.ID).
		Delete(r); err != nil {
		return web.Fail(err)
	}

	return web.NoContent()
}

func expiresValue(v *int64) int64 {
	if v == nil {
		return 0
	}
	return *v
}
