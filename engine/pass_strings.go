package engine

import (
	"fmt"
	"math/rand"
	"strconv"
)

// EncryptStrings moves every string literal into a single encrypted pool and
// replaces the literals with indexed lookups. Returns the number of literals
// moved.
func EncryptStrings(b *Block, rnd *rand.Rand, reserved map[string]bool) int {
	var values []string
	seen := map[string]bool{}
	WalkBlock(b, nil, func(e Expr) {
		if s, ok := e.(*StringExpr); ok && !seen[s.Value] {
			seen[s.Value] = true
			values = append(values, s.Value)
		}
	})
	if len(values) == 0 {
		return 0
	}

	perm := rnd.Perm(len(values))
	order := make([]string, len(values))
	for i, p := range perm {
		order[i] = values[p]
	}
	index := make(map[string]int, len(order))
	for i, v := range order {
		index[v] = i + 1
	}

	var blob []byte
	for _, s := range order {
		n := len(s)
		if n > 65535 {
			n = 65535
			s = s[:n]
		}
		blob = append(blob, byte(n>>8), byte(n))
		blob = append(blob, s...)
	}

	seed := rnd.Int63n(2147483000) + 1
	enc := streamCrypt(blob, seed)
	alpha := newAlphabet(rnd)
	encoded := base85Encode(enc, alpha)

	namer := NewNamer(rnd, reserved)
	alphaName := namer.Fresh()
	revName := namer.Fresh()
	b85Name := namer.Fresh()
	streamName := namer.Fresh()
	blobName := namer.Fresh()
	poolName := namer.Fresh()
	for _, n := range []string{alphaName, revName, b85Name, streamName, blobName, poolName} {
		reserved[n] = true
	}

	code := fmt.Sprintf("local %s=%q\n", alphaName, alpha)
	code += luaBase85(alphaName, revName, b85Name)
	code += luaStream(streamName)
	code += fmt.Sprintf("local %s=%s(%s(%q),(%d+%d))\n", blobName, streamName, b85Name, encoded, seed/2, seed-seed/2)
	code += fmt.Sprintf("local %s={}\ndo\nlocal p=1\nfor i=1,%d do\nlocal n=string.byte(%s,p)*256+string.byte(%s,p+1)\n%s[i]=string.sub(%s,p+2,p+1+n)\np=p+2+n\nend\nend", poolName, len(order), blobName, blobName, poolName, blobName)

	b.Stmts = append([]Stmt{&RawStmt{Code: code}}, b.Stmts...)

	rewriteBlock(b, func(e Expr) Expr {
		s, ok := e.(*StringExpr)
		if !ok {
			return e
		}
		i, ok := index[s.Value]
		if !ok {
			return e
		}
		return &IndexExpr{
			Line: s.Line,
			Obj:  &NameExpr{Line: s.Line, Name: poolName},
			Key:  &NumberExpr{Line: s.Line, Raw: strconv.Itoa(i)},
		}
	})

	return len(order)
}
