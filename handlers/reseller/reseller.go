package reseller

import (
	"fmt"
	"go.laravel.com/auth"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"
	"time"

	"app/models"
	"app/policies"
	"app/services"
)

// Overview reports the reseller's balance, recent ledger rows, and key counts.
func Overview(r *web.Request) *web.Response {
	user := r.User[models.User]()
	if user == nil {
		return web.Abort(401)
	}
	if err := auth.Authorize(r, policies.GenerateLicenseKeys()); err != nil {
		return web.Fail(err)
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

	unused, err := model.Query[models.LicenseKey]().
		WhereEq("reseller_id", user.ID).
		WhereEq("status", models.LicenseUnused).
		Count(r)
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(map[string]any{
		"balance": credit.Balance,
		"unused":  unused,
		"ledger":  ledger,
	})
}

// GenerateRequest asks for a batch of keys for one plan.
type GenerateRequest struct {
	PlanID   int64 `json:"plan_id"`
	Quantity int64 `json:"quantity"`
}

func (f *GenerateRequest) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.PlanID, rule.Required, rule.Min(1)),
		rule.Field(&f.Quantity, rule.Required, rule.Min(1), rule.Max(100)),
	)
}

// Generate issues license keys and debits the reseller's balance.
func Generate(r *web.Request) *web.Response {
	user := r.User[models.User]()
	if user == nil {
		return web.Abort(401)
	}
	if err := auth.Authorize(r, policies.GenerateLicenseKeys()); err != nil {
		return web.Fail(err)
	}

	form, err := r.Validate[GenerateRequest]()
	if err != nil {
		return web.Fail(err)
	}

	plan, err := model.Find[models.Plan](r, form.PlanID)
	if err != nil {
		return web.Fail(err)
	}
	if !plan.IsActive {
		return web.Fail(web.Errorf(422, "That plan is not available."))
	}

	credit, err := model.Query[models.ResellerCredit]().WhereEq("user_id", user.ID).First(r)
	if err != nil && !db.IsNotFound(err) {
		return web.Fail(err)
	}
	if !user.IsAdmin() && credit.Balance < form.Quantity {
		return web.Fail(web.Errorf(402, "Not enough credits. You have %d and need %d.", credit.Balance, form.Quantity))
	}

	keys := make([]models.LicenseKey, 0, form.Quantity)
	issued := make([]string, 0, form.Quantity)
	for i := int64(0); i < form.Quantity; i++ {
		value, err := services.NewLicenseKey()
		if err != nil {
			return web.Fail(err)
		}
		issued = append(issued, value)
		keys = append(keys, models.LicenseKey{
			ResellerID:   user.ID,
			PlanID:       plan.ID,
			Key:          value,
			DurationDays: plan.DurationDays,
			Status:       models.LicenseUnused,
		})
	}

	if err := model.CreateMany(r, keys); err != nil {
		return web.Fail(err)
	}

	if !user.IsAdmin() {
		remaining := credit.Balance - form.Quantity
		credit.Balance = remaining
		if credit.ID == 0 {
			credit = models.ResellerCredit{UserID: user.ID, Balance: remaining}
			if err := model.Create(r, &credit); err != nil {
				return web.Fail(err)
			}
		} else if _, err := model.Query[models.ResellerCredit]().
			WhereEq("id", credit.ID).
			Update(r, db.Values{"balance": remaining}); err != nil {
			return web.Fail(err)
		}

		tx := models.CreditTransaction{
			UserID:       user.ID,
			Amount:       -form.Quantity,
			BalanceAfter: remaining,
			Reason:       "license keys",
		}
		ref := plan.Slug
		tx.Reference = &ref
		if err := model.Create(r, &tx); err != nil {
			return web.Fail(err)
		}
	}

	return web.Created(map[string]any{
		"plan":    plan.Slug,
		"keys":    issued,
		"count":   len(issued),
		"balance": credit.Balance,
		"unused":  form.Quantity,
	})
}

// Index lists the reseller's issued keys.
func Index(r *web.Request) *web.Response {
	user := r.User[models.User]()
	if user == nil {
		return web.Abort(401)
	}
	if err := auth.Authorize(r, policies.GenerateLicenseKeys()); err != nil {
		return web.Fail(err)
	}

	list, err := model.Query[models.LicenseKey]().
		WhereEq("reseller_id", user.ID).
		Latest("created_at").
		Limit(200).
		Get(r)
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(list)
}

// Revoke voids an unused key issued by this reseller.
func Revoke(r *web.Request) *web.Response {
	user := r.User[models.User]()
	if user == nil {
		return web.Abort(401)
	}

	key, err := model.Find[models.LicenseKey](r, r.PathValue("key"))
	if err != nil {
		return web.Fail(err)
	}
	if err := auth.Authorize(r, policies.RevokeLicenseKey(&key)); err != nil {
		return web.Fail(err)
	}
	if key.Status != models.LicenseUnused {
		return web.Fail(web.Errorf(422, "Only unused keys can be revoked."))
	}

	if _, err := model.Query[models.LicenseKey]().
		WhereEq("id", key.ID).
		Update(r, db.Values{"status": models.LicenseRevoked}); err != nil {
		return web.Fail(err)
	}

	return web.NoContent()
}

// RedeemRequest is the buyer's redemption form.
type RedeemRequest struct {
	Key string `json:"key"`
}

func (f *RedeemRequest) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Key, rule.Required, rule.Max(32)),
	)
}

// Redeem consumes a license key and opens a subscription for the caller.
func Redeem(r *web.Request) *web.Response {
	user := r.User[models.User]()
	if user == nil {
		return web.Abort(401)
	}

	form, err := r.Validate[RedeemRequest]()
	if err != nil {
		return web.Fail(err)
	}

	value := services.NormalizeLicenseKey(form.Key)

	key, err := model.Query[models.LicenseKey]().
		WhereEq("key", value).
		WhereEq("status", models.LicenseUnused).
		First(r)
	if err != nil {
		if db.IsNotFound(err) {
			return web.Fail(web.Errorf(422, "That key is not valid or has already been used."))
		}
		return web.Fail(err)
	}

	sub, err := services.From(r).StartSubscription(r, user.ID, key.PlanID, models.SourceReseller, key.DurationDays)
	if err != nil {
		return web.Fail(err)
	}

	if _, err := model.Query[models.LicenseKey]().
		WhereEq("id", key.ID).
		Update(r, db.Values{
			"status":      models.LicenseRedeemed,
			"redeemed_by": user.ID,
			"redeemed_at": sub.StartsAt,
		}); err != nil {
		return web.Fail(err)
	}

	if plan, err := model.Find[models.Plan](r, key.PlanID); err == nil {
		_ = services.From(r).Notify(r, user, fmt.Sprintf(
			"XORCIST: %s aktif sampai %s. Kode lisensi kamu sudah terpakai.",
			plan.Name, endsAtText(sub.EndsAt),
		))
	}

	return web.JSON(map[string]any{
		"subscription": sub,
		"ends_at":      sub.EndsAt,
	})
}

func endsAtText(t *time.Time) string {
	if t == nil {
		return "tanpa batas"
	}
	return t.UTC().Format("2 Jan 2006")
}
