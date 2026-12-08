package policies

import (
	"context"

	"go.laravel.com/auth"

	"app/models"
)

// ViewJob lets the owner (or an administrator) read a protected job.
func ViewJob(job *models.EncodeJob) auth.Ability[models.User] {
	return func(_ context.Context, user *models.User) error {
		return auth.Allow(user.IsAdmin() || user.ID == job.UserID)
	}
}

// DeleteJob lets the owner (or an administrator) remove a job.
func DeleteJob(job *models.EncodeJob) auth.Ability[models.User] {
	return func(_ context.Context, user *models.User) error {
		return auth.Allow(user.IsAdmin() || user.ID == job.UserID)
	}
}

// DeleteAPIKey lets a user revoke one of their own keys.
func DeleteAPIKey(key *models.APIKey) auth.Ability[models.User] {
	return func(_ context.Context, user *models.User) error {
		return auth.Allow(user.ID == key.UserID)
	}
}

// RevokeLicenseKey lets the issuing reseller (or an administrator) void a key.
func RevokeLicenseKey(key *models.LicenseKey) auth.Ability[models.User] {
	return func(_ context.Context, user *models.User) error {
		return auth.Allow(user.IsAdmin() || user.ID == key.ResellerID)
	}
}
