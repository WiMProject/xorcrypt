package models

import "time"

// Plan is a purchasable access tier. DurationDays drives subscription length;
// MaxBytes caps a single protected payload, zero meaning unlimited.
type Plan struct {
	ID           int64     `json:"id"`
	Name         string    `json:"name"`
	Slug         string    `json:"slug"`
	Description  *string   `json:"description"`
	PriceCents   int64     `json:"price_cents" db:",default"`
	Currency     string    `json:"currency" db:",default"`
	DurationDays int64     `json:"duration_days"`
	MaxBytes     int64     `json:"max_bytes" db:",default"`
	Profile      string    `json:"profile" db:",default"`
	IsTrial      bool      `json:"is_trial" db:",default"`
	IsActive     bool      `json:"is_active" db:",default"`
	SortOrder    int64     `json:"sort_order" db:",default"`
	CreatedAt    time.Time `json:"created_at"`
	UpdatedAt    time.Time `json:"updated_at"`
}
