package commands

import (
	"context"

	"go.laravel.com/schedule"
)

func Schedule(ctx context.Context, s *schedule.Schedule) {
	s.Command("inspire").Hourly()

	// Close finished windows every ten minutes so entitlement lookups stay
	// honest without a request-time sweep.
	s.Command("xorcist:expire").EveryTenMinutes().WithoutOverlapping()

	// Output blobs are the heaviest column in the database; keep a month.
	s.Command("xorcist:prune", "--days", "30").Daily().WithoutOverlapping()
}
