package engine

import (
	"math/rand"
)

// Options drives the protection pipeline. The zero value is a sane default;
// use DefaultOptions and adjust.
type Options struct {
	// Seed makes output reproducible. Zero picks a random seed.
	Seed int64

	Flatten    bool
	MinFlatten int
	Noise      int
	DeadFuncs  int
	Numbers    int

	AliasGlobals bool
	PoolStrings  bool
	Rename       bool

	Pack       bool
	Chunks     int
	Watermark  string
	License    *License
	AntiDebug  bool
	AntiTamper bool
}

// Stats reports what each stage actually did.
type Stats struct {
	Strings   int
	Numbers   int
	Flattened int
	Aliased   int
	Dead      int
	BytesIn   int
	BytesOut  int
}

// Result is the protected output plus its stage statistics.
type Result struct {
	Source string
	Stats  Stats
}

// DefaultOptions is the recommended production profile.
func DefaultOptions() Options {
	return Options{
		Flatten:      true,
		MinFlatten:   3,
		Noise:        1,
		DeadFuncs:    3,
		Numbers:      1,
		AliasGlobals: true,
		PoolStrings:  true,
		Rename:       true,
		Pack:         true,
		AntiDebug:    true,
		AntiTamper:   true,
	}
}

// Profile selects a preset transform stack.
type Profile string

const (
	ProfileLight    Profile = "light"
	ProfileStandard Profile = "standard"
	ProfileMax      Profile = "max"
)

// OptionsForProfile expands a profile into concrete options.
func OptionsForProfile(p Profile) Options {
	switch p {
	case ProfileLight:
		return Options{
			Numbers:      1,
			PoolStrings:  true,
			Rename:       true,
			AliasGlobals: true,
			Pack:         true,
			AntiTamper:   true,
		}
	case ProfileMax:
		o := DefaultOptions()
		o.Noise = 2
		o.DeadFuncs = 6
		o.Numbers = 2
		o.MinFlatten = 2
		o.Chunks = 0
		return o
	default:
		return DefaultOptions()
	}
}

// Protect parses Lua source, applies the enabled transforms, emits minified
// code, and optionally wraps the result in an encrypted loader.
func Protect(src string, opts Options) (*Result, error) {
	rnd := rand.New(rand.NewSource(opts.Seed))
	if opts.Seed == 0 {
		rnd = rand.New(rand.NewSource(rnd.Int63()))
	}

	ast, err := Parse(src)
	if err != nil {
		return nil, err
	}

	reserved := collectIdentifiers(ast)
	namer := NewNamer(rnd, reserved)

	stats := Stats{BytesIn: len(src)}

	if opts.Flatten {
		stats.Flattened = FlattenAll(ast, rnd, namer, opts.MinFlatten)
	}
	if opts.Numbers > 0 {
		stats.Numbers = ObfuscateNumbers(ast, rnd, opts.Numbers)
	}
	if opts.Noise > 0 {
		InjectNoise(ast, rnd, reserved, opts.Noise)
	}
	if opts.DeadFuncs > 0 {
		stats.Dead = InjectDeadFunctions(ast, rnd, reserved, opts.DeadFuncs)
	}
	if opts.AliasGlobals {
		stats.Aliased = AliasGlobals(ast, rnd, reserved)
	}
	if opts.PoolStrings {
		stats.Strings = EncryptStrings(ast, rnd, reserved)
	}
	if opts.Rename {
		Rename(ast, namer)
	}

	out := Emit(ast, EmitOptions{})

	if opts.Pack {
		packed, err := Pack(out, rnd, PackOptions{
			Seed:       opts.Seed,
			Chunks:     opts.Chunks,
			Watermark:  opts.Watermark,
			License:    opts.License,
			AntiDebug:  opts.AntiDebug,
			AntiTamper: opts.AntiTamper,
		})
		if err != nil {
			return nil, err
		}
		out = packed
	}

	stats.BytesOut = len(out)
	return &Result{Source: out, Stats: stats}, nil
}

// ProtectBody runs the transforms but skips the loader, useful for debugging
// and for callers that want to wrap the output themselves.
func ProtectBody(src string, opts Options) (*Result, error) {
	opts.Pack = false
	return Protect(src, opts)
}
