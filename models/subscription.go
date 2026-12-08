package models

import "time"

// Subscription status values.
const (
	SubscriptionActive    = "active"
	SubscriptionExpired   = "expired"
	SubscriptionCancelled = "cancelled"
)

// Subscription sources.
const (
	SourceTrial    = "trial"
	SourcePurchase = "purchase"
	SourceReseller = "reseller"
	SourceAdmin    = "admin"
)

// Subscription links a user to a plan for a bounded window.
type Subscription struct {
	ID        int64      `json:"id"`
	UserID    int64      `json:"user_id"`
	PlanID    int64      `json:"plan_id"`
	Status    string     `json:"status" db:",default"`
	Source    string     `json:"source" db:",default"`
	StartsAt  time.Time  `json:"starts_at"`
	EndsAt    *time.Time `json:"ends_at"`
	CreatedAt time.Time  `json:"created_at"`
	UpdatedAt time.Time  `json:"updated_at"`

	Plan *Plan `json:"plan,omitzero" model:"belongs_to"`
}

// Active reports whether the subscription currently grants access.
func (s *Subscription) Active(now time.Time) bool {
	if s == nil || s.Status != SubscriptionActive {
		return false
	}
	if now.Before(s.StartsAt) {
		return false
	}
	return s.EndsAt == nil || now.Before(*s.EndsAt)
}
