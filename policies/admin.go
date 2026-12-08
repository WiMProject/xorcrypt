package policies

import (
	"context"

	"go.laravel.com/auth"

	"app/models"
)

// ViewAdminDashboard gates the admin overview.
func ViewAdminDashboard() auth.Ability[models.User] {
	return func(_ context.Context, user *models.User) error {
		return auth.Allow(user.IsAdmin())
	}
}

// ManageUsers gates role changes and manual plan grants.
func ManageUsers() auth.Ability[models.User] {
	return func(_ context.Context, user *models.User) error {
		return auth.Allow(user.IsAdmin())
	}
}

// ManageResellerCredit gates balance adjustments.
func ManageResellerCredit() auth.Ability[models.User] {
	return func(_ context.Context, user *models.User) error {
		return auth.Allow(user.IsAdmin())
	}
}

// GenerateLicenseKeys gates reseller key generation. Administrators always pass.
func GenerateLicenseKeys() auth.Ability[models.User] {
	return func(_ context.Context, user *models.User) error {
		return auth.Allow(user.IsReseller())
	}
}
