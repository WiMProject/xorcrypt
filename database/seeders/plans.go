package seeders

import (
	"context"

	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/models"
)

type planSeed struct {
	Slug        string
	Name        string
	Description string
	PriceCents  int64
	Duration    int64
	MaxBytes    int64
	Profile     string
	IsTrial     bool
	Sort        int64
}

var defaultPlans = []planSeed{
	{
		Slug:        "trial-3",
		Name:        "Trial 3 Days",
		Description: "Three days of standard protection to test the pipeline.",
		PriceCents:  0,
		Duration:    3,
		MaxBytes:    64 * 1024,
		Profile:     "standard",
		IsTrial:     true,
		Sort:        10,
	},
	{
		Slug:        "trial-7",
		Name:        "Trial 7 Days",
		Description: "A full week of standard protection.",
		PriceCents:  0,
		Duration:    7,
		MaxBytes:    128 * 1024,
		Profile:     "standard",
		IsTrial:     true,
		Sort:        20,
	},
	{
		Slug:        "starter-10",
		Name:        "Starter 10 Days",
		Description: "Ten days, standard profile, 256 KB per build.",
		PriceCents:  499,
		Duration:    10,
		MaxBytes:    256 * 1024,
		Profile:     "standard",
		Sort:        30,
	},
	{
		Slug:        "pro-20",
		Name:        "Pro 20 Days",
		Description: "Twenty days, maximum profile, 1 MB per build.",
		PriceCents:  899,
		Duration:    20,
		MaxBytes:    1024 * 1024,
		Profile:     "max",
		Sort:        40,
	},
	{
		Slug:        "elite-35",
		Name:        "Elite 35 Days",
		Description: "Thirty-five days, maximum profile, 2 MB per build.",
		PriceCents:  1399,
		Duration:    35,
		MaxBytes:    2 * 1024 * 1024,
		Profile:     "max",
		Sort:        50,
	},
	{
		Slug:        "annual",
		Name:        "Annual",
		Description: "A full year, maximum profile, 8 MB per build.",
		PriceCents:  9900,
		Duration:    365,
		MaxBytes:    8 * 1024 * 1024,
		Profile:     "max",
		Sort:        60,
	},
}

func plans(ctx context.Context) error {
	for _, p := range defaultPlans {
		_, _, err := model.UpdateOrCreate[models.Plan](ctx,
			db.Values{"slug": p.Slug},
			db.Values{
				"name":          p.Name,
				"description":   p.Description,
				"price_cents":   p.PriceCents,
				"currency":      "USD",
				"duration_days": p.Duration,
				"max_bytes":     p.MaxBytes,
				"profile":       p.Profile,
				"is_trial":      p.IsTrial,
				"is_active":     true,
				"sort_order":    p.Sort,
			},
		)
		if err != nil {
			return err
		}
	}
	return nil
}
