package services

import (
	"context"
	"strings"

	laravel "go.laravel.com"
	"go.laravel.com/config"

	"app/models"
)

type Services struct {
	wa *WhatsApp
}

func New(env *config.Env, app *laravel.App) Services {
	return Services{
		wa: NewWhatsApp(WAOptions{
			Provider: env.String("WA_PROVIDER", WAProviderLog),
			Token:    env.String("WA_TOKEN", ""),
			Endpoint: env.String("WA_ENDPOINT", ""),
			PhoneID:  env.String("WA_PHONE_ID", ""),
			Sender:   env.String("WA_SENDER", ""),
		}),
	}
}

func From(ctx context.Context) *Services {
	return laravel.ServicesOf[*Services](ctx)
}

// WhatsApp returns the outbound messaging client.
func (s *Services) WhatsApp() *WhatsApp {
	if s == nil {
		return nil
	}
	return s.wa
}

// Notify sends a WhatsApp message to the account's phone number. A missing
// number or an unconfigured gateway is not an error: notifications are a
// courtesy, never a reason to fail a request.
func (s *Services) Notify(ctx context.Context, user *models.User, text string) error {
	if s == nil || s.wa == nil || !s.wa.Enabled() {
		return nil
	}
	if user == nil || strings.TrimSpace(user.Phone) == "" {
		return nil
	}

	return s.wa.Send(ctx, user.Phone, text)
}
