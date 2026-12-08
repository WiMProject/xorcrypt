package commands

import (
	"context"
	"time"

	"go.laravel.com/console"

	"app/services"
)

// Expire closes subscription windows that have run out so entitlement lookups
// only ever see live rows.
type Expire struct{}

func (*Expire) Name() string { return "xorcist:expire" }
func (*Expire) Description() string {
	return "Expire finished subscriptions and stale license keys"
}

func (e *Expire) Run(ctx context.Context, c *console.Console) error {
	now := time.Now().UTC()
	svc := services.From(ctx)

	subs, err := svc.ExpireSubscriptions(ctx, now)
	if err != nil {
		return err
	}

	keys, err := svc.ExpireLicenseKeys(ctx, now)
	if err != nil {
		return err
	}

	c.Successf("Expired %d subscriptions and %d license keys.", subs, keys)
	return nil
}
