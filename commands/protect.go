package commands

import (
	"context"
	"flag"
	"os"
	"path/filepath"
	"strings"

	laravel "go.laravel.com"
	"go.laravel.com/console"

	"app/engine"
)

// Protect runs the engine over a Lua file so the output can be inspected or
// shipped by hand.
type Protect struct {
	profile   string
	out       string
	seed      int64
	watermark string
	noPack    bool
}

func (*Protect) Name() string { return "xorcist:protect" }
func (*Protect) Description() string {
	return "Protect a Lua file with the XORCIST engine"
}

func (p *Protect) Flags(flags *flag.FlagSet) {
	flags.StringVar(&p.profile, "profile", "standard", "Transform profile: `light`, `standard`, or `max`")
	flags.StringVar(&p.out, "out", "", "Write the result to this `path` instead of stdout")
	flags.Int64Var(&p.seed, "seed", 0, "Deterministic seed; zero picks a random one")
	flags.StringVar(&p.watermark, "watermark", "", "Comment stamped at the top of the output")
	flags.BoolVar(&p.noPack, "no-pack", false, "Skip the encrypted loader and print the transformed body")
}

func (*Protect) Arguments() []laravel.Argument {
	return []laravel.Argument{
		{Name: "PATH", Description: "The Lua file to protect", Required: true},
	}
}

func (p *Protect) Run(ctx context.Context, c *console.Console) error {
	if len(c.Args) == 0 {
		c.Error("No input file given.")
		return nil
	}

	path := c.Args[0]
	src, err := os.ReadFile(path)
	if err != nil {
		return err
	}

	opts := engine.OptionsForProfile(engine.Profile(strings.ToLower(p.profile)))
	opts.Seed = p.seed
	opts.Watermark = p.watermark
	opts.Pack = !p.noPack

	res, err := engine.Protect(string(src), opts)
	if err != nil {
		c.Errorf("%s: %v", filepath.Base(path), err)
		return nil
	}

	c.Stepf("%s  %d -> %d bytes  strings=%d numbers=%d flattened=%d dead=%d",
		filepath.Base(path), res.Stats.BytesIn, res.Stats.BytesOut,
		res.Stats.Strings, res.Stats.Numbers, res.Stats.Flattened, res.Stats.Dead)

	if p.out == "" {
		c.NewLine()
		c.Line(res.Source)
		return nil
	}

	if err := os.WriteFile(p.out, []byte(res.Source), 0o644); err != nil {
		return err
	}
	c.Successf("Wrote %s", p.out)
	return nil
}
