package services

import (
	"context"
	"errors"
	"strings"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/models"
)

// Access is the resolved entitlement for one user at one moment.
type Access struct {
	User         *models.User
	Subscription *models.Subscription
	Plan         *models.Plan
}

// Unlimited is true for administrators, who ignore plan caps.
func (a *Access) Unlimited() bool {
	return a != nil && a.User != nil && a.User.IsAdmin()
}

// Profile is the strongest transform profile the account may request.
func (a *Access) Profile() string {
	if a.Unlimited() {
		return "max"
	}
	if a.Plan == nil {
		return ""
	}
	return a.Plan.Profile
}

// MaxBytes caps a single payload; zero means no cap.
func (a *Access) MaxBytes() int64 {
	if a.Unlimited() {
		return 0
	}
	if a.Plan == nil {
		return 0
	}
	return a.Plan.MaxBytes
}

// ExpiresAt reports when access ends, nil for unlimited accounts.
func (a *Access) ExpiresAt() *time.Time {
	if a.Unlimited() || a.Subscription == nil {
		return nil
	}
	return a.Subscription.EndsAt
}

var ErrNoAccess = errors.New("services: no active subscription")

// Access resolves the account's current entitlement. Administrators always
// resolve, everyone else needs an active subscription window.
func (s *Services) Access(ctx context.Context, user *models.User) (*Access, error) {
	if user == nil {
		return nil, ErrNoAccess
	}

	out := &Access{User: user}
	if user.IsAdmin() {
		return out, nil
	}

	now := time.Now().UTC()
	sub, err := model.Query[models.Subscription]().
		WhereEq("user_id", user.ID).
		WhereEq("status", models.SubscriptionActive).
		WhereLe("starts_at", now).
		WhereGroup(func(q *model.Builder[models.Subscription]) *model.Builder[models.Subscription] {
			return q.WhereNull("ends_at").OrWhereGt("ends_at", now)
		}).
		OrderByDesc("ends_at").
		First(ctx)
	if err != nil {
		if db.IsNotFound(err) {
			return out, nil
		}
		return nil, err
	}

	plan, err := model.Find[models.Plan](ctx, sub.PlanID)
	if err != nil && !db.IsNotFound(err) {
		return nil, err
	}
	if err == nil {
		out.Plan = &plan
	}

	out.Subscription = &sub
	return out, nil
}

// profileRank orders the transform profiles from lightest to heaviest.
var profileRank = map[string]int{"light": 1, "standard": 2, "max": 3}

// ClampProfile lowers a requested profile to what the account may use.
func (a *Access) ClampProfile(requested string) string {
	requested = strings.ToLower(strings.TrimSpace(requested))
	if requested == "" {
		requested = "standard"
	}
	allowed := a.Profile()
	if allowed == "" {
		return requested
	}
	if profileRank[requested] > profileRank[allowed] {
		return allowed
	}
	return requested
}

// CheckPayload rejects a request that exceeds the account's byte cap.
func (a *Access) CheckPayload(size int) error {
	if max := a.MaxBytes(); max > 0 && int64(size) > max {
		return ErrPayloadTooLarge
	}
	return nil
}

// layerCeiling is the deepest dial each transform profile may reach.
var layerCeiling = map[string]int{"light": 4, "standard": 8, "max": engineMaxLayers}

const engineMaxLayers = 12

// MaxLayers is the deepest layer count the account may request.
func (a *Access) MaxLayers() int {
	if a.Unlimited() {
		return engineMaxLayers
	}
	if a.Plan == nil {
		return 2
	}
	if n, ok := layerCeiling[a.Plan.Profile]; ok {
		return n
	}
	return 6
}

// ClampLayers bounds a requested depth to the account ceiling.
func (a *Access) ClampLayers(requested int) int {
	if requested < 1 {
		requested = 1
	}
	if max := a.MaxLayers(); requested > max {
		return max
	}
	return requested
}

// ErrPayloadTooLarge is returned when the source exceeds the plan cap.
var ErrPayloadTooLarge = errors.New("services: payload exceeds plan limit")

// StartSubscription opens a new window for a user, deactivating any previous
// active row so only one subscription is live at a time.
func (s *Services) StartSubscription(ctx context.Context, userID, planID int64, source string, days int64) (*models.Subscription, error) {
	now := time.Now().UTC()

	// Extend from the current end when one is still in the future.
	start := now
	if current, err := model.Query[models.Subscription]().
		WhereEq("user_id", userID).
		WhereEq("status", models.SubscriptionActive).
		WhereGt("ends_at", now).
		OrderByDesc("ends_at").
		First(ctx); err == nil && current.EndsAt != nil {
		start = *current.EndsAt
	}

	if _, err := model.Query[models.Subscription]().
		WhereEq("user_id", userID).
		WhereEq("status", models.SubscriptionActive).
		Update(ctx, db.Values{"status": models.SubscriptionExpired, "updated_at": now}); err != nil {
		return nil, err
	}

	end := start.AddDate(0, 0, int(days))
	sub := models.Subscription{
		UserID:   userID,
		PlanID:   planID,
		Status:   models.SubscriptionActive,
		Source:   source,
		StartsAt: now,
		EndsAt:   &end,
	}
	if err := model.Create(ctx, &sub); err != nil {
		return nil, err
	}
	return &sub, nil
}

// HasUsedTrial reports whether the user already consumed a trial window.
func (s *Services) HasUsedTrial(ctx context.Context, userID int64) (bool, error) {
	return model.Query[models.Subscription]().
		WhereEq("user_id", userID).
		WhereEq("source", models.SourceTrial).
		Exists(ctx)
}
