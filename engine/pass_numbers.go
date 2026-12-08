package engine

import (
	"math"
	"math/rand"
	"strconv"
	"strings"
)

// parseLuaNumber converts any Lua/Luau numeric literal into a float64.
func parseLuaNumber(raw string) (float64, bool) {
	s := strings.ReplaceAll(raw, "_", "")
	lower := strings.ToLower(s)
	switch {
	case strings.HasPrefix(lower, "0x"):
		if strings.ContainsAny(lower, "p.") {
			v, err := strconv.ParseFloat(lower, 64)
			return v, err == nil
		}
		v, err := strconv.ParseUint(lower[2:], 16, 64)
		if err != nil {
			return 0, false
		}
		return float64(v), true
	case strings.HasPrefix(lower, "0b"):
		var v uint64
		digits := lower[2:]
		if digits == "" {
			return 0, false
		}
		for i := 0; i < len(digits); i++ {
			if digits[i] != '0' && digits[i] != '1' {
				return 0, false
			}
			v = v<<1 | uint64(digits[i]-'0')
		}
		return float64(v), true
	}
	v, err := strconv.ParseFloat(s, 64)
	if err != nil {
		return 0, false
	}
	return v, true
}

func numberLiteral(v float64) Expr {
	return &NumberExpr{Raw: formatNumber(v)}
}

// encodeNumber splits a numeric literal into an equivalent expression.
func encodeNumber(v float64, rnd *rand.Rand, strength int) Expr {
	if v == math.Trunc(v) && math.Abs(v) < 9e15 {
		var expr Expr = numberLiteral(v)
		for i := 0; i < strength; i++ {
			b := int64(rnd.Intn(4001) - 2000)
			expr = &BinExpr{
				Op: "+",
				L:  &BinExpr{Op: "-", L: expr, R: numberLiteral(float64(b))},
				R:  numberLiteral(float64(b)),
			}
		}
		return &ParenExpr{E: expr}
	}

	short := strconv.FormatFloat(v, 'f', -1, 64)
	if dot := strings.IndexByte(short, '.'); dot >= 0 {
		mantissa := strings.Replace(short, ".", "", 1)
		scale := len(short) - dot - 1
		m, err := strconv.ParseInt(mantissa, 10, 64)
		if err == nil && scale > 0 && scale <= 15 {
			denom := math.Pow10(scale)
			if float64(m)/denom == v {
				return &ParenExpr{E: &BinExpr{
					Op: "/",
					L:  numberLiteral(float64(m)),
					R:  numberLiteral(denom),
				}}
			}
		}
	}
	return numberLiteral(v)
}

// ObfuscateNumbers replaces numeric literals with arithmetic expressions.
func ObfuscateNumbers(b *Block, rnd *rand.Rand, strength int) int {
	if strength < 1 {
		strength = 1
	}
	count := 0
	rewriteBlock(b, func(e Expr) Expr {
		n, ok := e.(*NumberExpr)
		if !ok {
			return e
		}
		v, ok := parseLuaNumber(n.Raw)
		if !ok {
			return e
		}
		count++
		return encodeNumber(v, rnd, strength)
	})
	return count
}
