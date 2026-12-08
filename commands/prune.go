package commands

import (
	"context"
	"flag"
	"time"

	"go.laravel.com/console"

	"app/services"
)

// Prune deletes encode jobs past their retention window. Output blobs dominate
// the table, so this is what keeps the database from growing forever.
type Prune struct {
	days int
	dry  bool
}

func (*Prune) Name() string { return "xorcist:prune" }
func (*Prune) Description() string {
	return "Delete encode jobs older than the retention window"
}

func (p *Prune) Flags(flags *flag.FlagSet) {
	flags.IntVar(&p.days, "days", 30, "Retain jobs newer than this many `days`")
	flags.BoolVar(&p.dry, "dry", false, "Report how many jobs would be deleted without deleting")
}

func (p *Prune) Run(ctx context.Context, c *console.Console) error {
	if p.days < 1 {
		c.Error("--days must be at least 1.")
		return nil
	}

	cutoff := time.Now().UTC().AddDate(0, 0, -p.days)
	svc := services.From(ctx)

	if p.dry {
		count, err := svc.CountJobsBefore(ctx, cutoff)
		if err != nil {
			return err
		}
		c.Stepf("Would delete %d jobs created before %s.", count, cutoff.Format(time.RFC3339))
		return nil
	}

	deleted, err := svc.PruneJobs(ctx, cutoff)
	if err != nil {
		return err
	}

	c.Successf("Deleted %d jobs created before %s.", deleted, cutoff.Format(time.RFC3339))
	return nil
}
