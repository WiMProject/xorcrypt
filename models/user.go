package models

import (
	"context"
	"time"

	"go.laravel.com/auth"
)

// Role values stored on users.role.
const (
	RoleUser     = "user"
	RoleReseller = "reseller"
	RoleAdmin    = "admin"
)

type User struct {
	ID               int64      `json:"id"`
	Name             string     `json:"name"`
	Email            string     `json:"email"`
	EmailVerifiedAt  *time.Time `json:"email_verified_at"`
	Password         string     `json:"-"`
	Role             string     `json:"role" db:",default"`
	Phone            string     `json:"phone" db:",default"`
	Headline         string     `json:"headline" db:",default"`
	DefaultProfile   string     `json:"default_profile" db:",default"`
	DefaultLayers    int        `json:"default_layers" db:",default"`
	DefaultWatermark string     `json:"default_watermark" db:",default"`
	DefaultBind      string     `json:"default_bind" db:",default"`
	ReduceMotion     bool       `json:"reduce_motion" db:",default"`
	RememberToken    *string    `json:"-"`
	CreatedAt        time.Time  `json:"created_at"`
	UpdatedAt        time.Time  `json:"updated_at"`
}

func CurrentUser(ctx context.Context) *User {
	return auth.User[User](ctx)
}

func (u *User) IsAdmin() bool {
	return u != nil && u.Role == RoleAdmin
}

func (u *User) IsReseller() bool {
	return u != nil && (u.Role == RoleReseller || u.Role == RoleAdmin)
}
